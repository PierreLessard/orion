package tools

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func plain(r Result) string { return ansi.Strip(r.Out) }

func TestJSONKeepsOrderAndSorts(t *testing.T) {
	r, err := JSONView(`{"b":1,"a":{"d":2,"c":[1,2]}}`, "", 0, false, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(r.Out, "{\n  \"b\": 1") {
		t.Fatalf("order lost:\n%s", r.Out)
	}
	r, _ = JSONView(`{"b":1,"a":{"d":2,"c":[1,2]}}`, "", 1, true, 0)
	if r.Out != `{"a":{"c":[1,2],"d":2},"b":1}` {
		t.Fatalf("got %s", r.Out)
	}
	r, _ = JSONView(`{"users":[{"name":"a"},{"name":"b"}]}`, "users.#.name", 1, false, 0)
	if r.Out != `["a","b"]` {
		t.Fatalf("query: %s", r.Out)
	}
	if _, err := JSONView("{\n  \"a\": 1,\n}", "", 0, false, 0); err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("want line number in error, got %v", err)
	}
	y, _ := JSONView(`{"z":"x","n":1.5,"ok":true,"nil":null}`, "", 2, false, 0)
	if y.Out != "z: x\nn: 1.5\nok: true\nnil: null\n" {
		t.Fatalf("yaml:\n%q", y.Out)
	}
	x, _ := JSONView(`{"a":{"b":[1,2]}}`, "", 3, false, 0)
	if !strings.Contains(x.Out, "<a>\n  <b>1</b>\n  <b>2</b>\n</a>") {
		t.Fatalf("xml:\n%s", x.Out)
	}
}

func TestJSONDiff(t *testing.T) {
	a, _ := ParseJSON(`{"name":"x","tags":["a","b"],"n":1,"gone":true}`)
	b, _ := ParseJSON(`{"name":"y","tags":["a"],"n":1.0,"new":{}}`)
	ops := DiffJSON(a, b, "")
	got := []string{}
	for _, o := range ops {
		got = append(got, o.Op+" "+o.Path)
	}
	want := "remove /gone|replace /name|remove /tags/1|add /new"
	if strings.Join(got, "|") != want {
		t.Fatalf("got %s", strings.Join(got, "|"))
	}
	a, _ = ParseJSON(`[{"id":1,"v":"a"},{"id":2,"v":"b"}]`)
	b, _ = ParseJSON(`[{"id":2,"v":"B"},{"id":3,"v":"c"}]`)
	ops = DiffJSON(a, b, "id")
	got = got[:0]
	for _, o := range ops {
		got = append(got, o.Op+" "+o.Path)
	}
	if strings.Join(got, "|") != "replace /1/v|remove /0|add /-" {
		t.Fatalf("keyed: %s", strings.Join(got, "|"))
	}
	r, err := JSONDiff("a: 1\nb: [1]", `{"a":1,"b":[1]}`, "", 0)
	if err != nil || r.Info != "equal" {
		t.Fatalf("yaml vs json: %v %+v", err, r)
	}
}

func TestRegex(t *testing.T) {
	r, err := Regex(`(?P<user>\w+)@(\w+)\.com`, "a@b.com, c@d.com", "$2", false, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if r.Info != "2 matches" || r.Copy != "b, d" || !strings.Contains(plain(r), "$1 user") {
		t.Fatalf("%+v", r)
	}
	if _, err := Regex(`(`, "x", "", false, false, false); err == nil {
		t.Fatal("want compile error")
	}
}

func TestBase(t *testing.T) {
	r, _ := BaseCodec("hello?>", 0, false)
	if r.Out != "aGVsbG8/Pg==" {
		t.Fatal(r.Out)
	}
	r, _ = BaseCodec("aGVsbG8_Pg", 0, true) // url-safe, no padding
	if r.Out != "hello?>" {
		t.Fatal(r.Out)
	}
	r, _ = BaseCodec("NBSWY3DP", 2, true)
	if r.Out != "hello" {
		t.Fatal(r.Out)
	}
	r, _ = BaseCodec("data:text/plain;base64,aGk=", 0, true)
	if r.Out != "hi" {
		t.Fatal(r.Out)
	}
}

func TestCase(t *testing.T) {
	cases := map[string]string{"camelCase": "parseHttpRequestV2", "snake_case": "parse_http_request_v2", "kebab-case": "parse-http-request-v2", "PascalCase": "ParseHttpRequestV2", "SCREAMING_SNAKE": "PARSE_HTTP_REQUEST_V2"}
	for name, want := range cases {
		if got := ConvertCase("parseHTTPRequest v2", name); got != want {
			t.Errorf("%s: got %s want %s", name, got, want)
		}
	}
	if s := Slug("Héllo, Wörld & Friends!"); s != "hello-world-friends" {
		t.Errorf("slug %s", s)
	}
}

func TestURL(t *testing.T) {
	if s := EncodeURIComponent("a b&c=d/é"); s != "a%20b%26c%3Dd%2F%C3%A9" {
		t.Fatal(s)
	}
	r, _ := URLTool("https://u:p@ex.com:8080/a/b?x=1&y=two%20words#frag", 0)
	out := plain(r)
	for _, want := range []string{"ex.com", "8080", "/a/b", "two words", "frag", "password"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
}

func TestHTMLToJSX(t *testing.T) {
	r, err := HTMLToJSX(`<div class="a" onclick="go()" style="margin-top: 4px; z-index: 2"><label for="x">{hi}</label><input disabled><br><!-- c --></div>`)
	if err != nil {
		t.Fatal(err)
	}
	want := `<div className="a" onClick="go()" style={{ marginTop: '4px', zIndex: 2 }}><label htmlFor="x">{'{'}hi{'}'}</label><input disabled /><br />{/* c */}</div>`
	if r.Out != want {
		t.Fatalf("got\n%s\nwant\n%s", r.Out, want)
	}
	r, _ = HTMLToJSX(`<svg viewBox="0 0 1 1"><path stroke-width="2"/></svg><p>x</p>`)
	if !strings.HasPrefix(r.Out, "<>\n") || !strings.Contains(r.Out, `viewBox="0 0 1 1"`) || !strings.Contains(r.Out, `strokeWidth="2"`) {
		t.Fatalf("svg/fragment:\n%s", r.Out)
	}
}

func TestCompressRoundTrip(t *testing.T) {
	for f := 1; f <= 3; f++ {
		c, err := Compress("hello hello hello", 1, f, false)
		if err != nil {
			t.Fatal(err)
		}
		d, err := Compress(c.Out, 0, 0, false) // auto-detect
		if err != nil || d.Out != "hello hello hello" {
			t.Fatalf("format %d: %v %q", f, err, d.Out)
		}
		if !strings.HasPrefix(d.Info, CompressFormats[f]) {
			t.Errorf("format %d detected as %s", f, d.Info)
		}
	}
}

func TestParseTime(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	tests := map[string]time.Time{
		"1764460800":           time.Unix(1764460800, 0),
		"1764460800123":        time.UnixMilli(1764460800123),
		"2026-01-02":           time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		"2026-01-02T03:04:05Z": time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		"now - 1d":             now.AddDate(0, 0, -1),
		"-2h":                  now.Add(-2 * time.Hour),
		"2026-01-31 + 1 month": time.Date(2026, 3, 3, 0, 0, 0, 0, time.UTC),
		"14:30":                time.Date(2026, 11, 30, 14, 30, 0, 0, time.UTC),
		"Jan 2, 2026":          time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	}
	for in, want := range tests {
		got, _, err := ParseTime(in, now, time.UTC)
		if err != nil || !got.Equal(want) {
			t.Errorf("%q: got %v (%v) want %v", in, got, err, want)
		}
	}
}

func TestCalendarDiff(t *testing.T) {
	a := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	b := time.Date(2026, 3, 20, 12, 30, 0, 0, time.UTC)
	y, m, d, rest := CalendarDiff(a, b)
	if y != 2 || m != 2 || d != 5 || rest != 2*time.Hour+30*time.Minute {
		t.Fatalf("%d %d %d %v", y, m, d, rest)
	}
	// Mon 2026-11-30 to Mon 2026-12-07 = 5 weekdays
	if n := Weekdays(time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)); n != 5 {
		t.Fatal(n)
	}
}

func TestDateFormat(t *testing.T) {
	toks := parseDateFormat("2006-01-02 15:04:05.000 MST", 0)
	want := []string{"%Y-%m-%d %H:%M:%S.%L %Z", "yyyy-MM-dd HH:mm:ss.SSS z", "YYYY-MM-DD HH:mm:ss.SSS z", `Y-m-d H:i:s.v T`}
	for i, d := range []int{1, 2, 3, 4} {
		got, missing := emitDateFormat(toks, d)
		if got != want[i] || len(missing) > 0 {
			t.Errorf("%s: got %q missing %v", DateDialects[d], got, missing)
		}
	}
	// strftime → Go, with literal text and compound tokens
	got, _ := emitDateFormat(parseDateFormat("%F at %T", 1), 0)
	if got != "2006-01-02 at 15:04:05" {
		t.Errorf("strftime→go %q", got)
	}
	// Go literal letters get quoted in LDML and bracketed in Moment
	got, _ = emitDateFormat(parseDateFormat("2006-01-02T15:04", 0), 2)
	if got != "yyyy-MM-dd'T'HH:mm" {
		t.Errorf("ldml quoting %q", got)
	}
	got, _ = emitDateFormat(parseDateFormat("yyyy-MM-dd'T'HH:mm", 2), 3)
	if got != "YYYY-MM-DD[T]HH:mm" {
		t.Errorf("moment %q", got)
	}
	ts := time.Date(2026, 3, 5, 7, 8, 9, 0, time.UTC)
	if s := renderDate(parseDateFormat("Mon Jan _2 3:04PM", 0), ts); s != "Thu Mar  5 7:08AM" {
		t.Errorf("render %q", s)
	}
}

func TestZones(t *testing.T) {
	for _, z := range []string{"PST", "europe/paris", "tokyo", "UTC+5:30", "new york", "America/Sao_Paulo"} {
		if _, _, err := ResolveZone(z, time.UTC); err != nil {
			t.Errorf("%s: %v", z, err)
		}
	}
	r, err := TimeZones("2026-07-01 12:00", "UTC", "Europe/London, Asia/Kolkata", time.Now(), time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	out := plain(r)
	if !strings.Contains(out, "13:00") || !strings.Contains(out, "17:30") || !strings.Contains(out, "BST") {
		t.Fatalf("\n%s", out)
	}
}

func TestTextCompare(t *testing.T) {
	r, _ := TextCompare("a\nb\nc", "a\nB\nc\nd", 0, false, false)
	if r.Info != "+2 −1 lines" || !strings.Contains(r.Copy, "- b\n+ B") {
		t.Fatalf("%+v", r)
	}
	r, _ = TextCompare("a  b\nc", "a b\nC", 0, true, true)
	if r.Info != "identical" {
		t.Fatal(r.Info)
	}
	r, _ = TextCompare("the quick fox", "the slow fox", 1, false, false)
	if r.Info != "+1 −1" {
		t.Fatal(r.Info)
	}
}

func TestJWT(t *testing.T) {
	s, err := JWTSign(`{"sub":"1","exp":4102444800}`, "secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	r, err := JWTDecode(s.Out, "secret", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	out := plain(r)
	if !strings.Contains(out, "signature verified") || !strings.Contains(out, "expires in") {
		t.Fatalf("\n%s", out)
	}
	r, _ = JWTDecode(s.Out, "wrong", time.Now())
	if !strings.Contains(plain(r), "signature invalid") {
		t.Fatal(plain(r))
	}
}

func TestRedactor(t *testing.T) {
	rd := NewRedactor()
	// Fake keys are assembled at runtime so secret scanners don't flag the repo.
	fakeKey := "sk-" + "ant-" + "api03-" + strings.Repeat("x", 24)
	in := "mail bob@example.com and bob@example.com, key " + fakeKey + ", card 4111 1111 1111 1111, password=hunter22, ip 10.0.0.1, gh ghp_" + strings.Repeat("a", 36)
	out, found := rd.Redact(in)
	for _, secret := range []string{"bob@example.com", "sk-ant", "4111", "hunter22", "10.0.0.1", "ghp_"} {
		if strings.Contains(out, secret) {
			t.Errorf("%q leaked: %s", secret, out)
		}
	}
	if found["EMAIL"] != 2 || strings.Count(out, "[EMAIL_1]") != 2 {
		t.Errorf("emails should share one placeholder: %s", out)
	}
	back, _ := rd.Restore(out)
	if back != in {
		t.Errorf("restore mismatch:\n%s\n%s", back, in)
	}
	if out, _ := rd.Redact("card 4111 1111 1111 1112"); strings.Contains(out, "CARD") {
		t.Errorf("non-Luhn number redacted as card: %s", out)
	}
}

func TestTokens(t *testing.T) {
	r, err := TokenCount("hello world", 0)
	if err != nil || r.Copy != "2" {
		t.Fatalf("%v %q", err, r.Copy)
	}
}

func TestAIClean(t *testing.T) {
	in := "“Hello”​ — it’s **bold** [1] ok\n\n\n\n## Head"
	r, _ := AIClean(in, true, true, true, 1)
	if r.Out != "\"Hello\" - it's bold ok\n\nHead" {
		t.Fatalf("%q", r.Out)
	}
}

func TestUnits(t *testing.T) {
	tests := map[string]string{"10 km to mi": "6.213711922 mi", "212 f to c": "100 °C", "1 GiB to MB": "1073.741824 MB", "1 kn to km/h": "1.852 km/h", "1 gallon to l": "3.785411784 l"}
	for in, want := range tests {
		r, err := Units(in)
		if err != nil || r.Out != want {
			t.Errorf("%s: got %q (%v) want %q", in, r.Out, err, want)
		}
	}
}

func TestChmod(t *testing.T) {
	tests := []struct {
		in   string
		want uint32
	}{{"755", 0o755}, {"-rwxr-x---", 0o750}, {"rwsr-xr-x", 0o4755}, {"u+x", 0o744}, {"go-r,u=rwx", 0o700}, {"a=rX", 0o444}, {"+t", 0o1644}}
	for _, tc := range tests {
		got, _, err := ParseMode(tc.in, 0o644)
		if err != nil || got != tc.want {
			t.Errorf("%s: got %o (%v) want %o", tc.in, got, err, tc.want)
		}
	}
	if s := ModeString(0o4755); s != "rwsr-xr-x" {
		t.Error(s)
	}
}

func TestChecksums(t *testing.T) {
	check := map[string]uint64{"CRC-8/SMBUS": 0xF4, "CRC-8/MAXIM": 0xA1, "CRC-16/ARC": 0xBB3D, "CRC-16/CCITT-FALSE": 0x29B1, "CRC-16/XMODEM": 0x31C3, "CRC-16/KERMIT": 0x2189, "CRC-16/MODBUS": 0x4B37}
	for _, p := range smallCRCs {
		if got := CRC(p, []byte("123456789")); got != check[p.name] {
			t.Errorf("%s: %X want %X", p.name, got, check[p.name])
		}
	}
	r, _ := Checksum("123456789", false)
	for _, want := range []string{"CBF43926", "E3069283", "FC891918", "995DC9BBDF1939FA", "091E01DE"} {
		if !strings.Contains(r.Out, want) {
			t.Errorf("missing %s", want)
		}
	}
	if !Luhn("79927398713") || LuhnCheckDigit("7992739871") != 3 {
		t.Error("luhn")
	}
}

func TestColor(t *testing.T) {
	for in, want := range map[string]string{"#f00": "#ff0000", "rgb(0 128 255)": "#0080ff", "hsl(120, 100%, 25%)": "#008000", "tomato": "#ff6347", "oklch(62.8% 0.2577 29.23)": "#ff0000", "hwb(0 0% 0%)": "#ff0000", "#00000080": "#00000080"} {
		c, err := ParseColor(in)
		if err != nil || c.Hex() != want {
			t.Errorf("%s: got %s (%v) want %s", in, c.Hex(), err, want)
		}
	}
	if r := Contrast(RGBA{0, 0, 0, 1}, RGBA{1, 1, 1, 1}); r < 20.99 || r > 21.01 {
		t.Error(r)
	}
}

func TestSIN(t *testing.T) {
	if !ValidSIN("046 454 286") || ValidSIN("046 454 287") {
		t.Fatal("known SIN check failed")
	}
	for seed := uint64(0); seed < 200; seed++ {
		r, err := SINs("3", 2, seed)
		if err != nil {
			t.Fatal(err)
		}
		lists := strings.Split(r.Copy, "\n\n")
		if len(lists) != 2 {
			t.Fatalf("want two lists, got %q", r.Copy)
		}
		for i, list := range lists {
			lines := strings.Split(list, "\n")
			if len(lines) != 4 || lines[0] != []string{"Regular", "Temporary"}[i] {
				t.Fatalf("list %d: %q", i, list)
			}
			temp := i == 1
			for _, s := range lines[1:] {
				if !ValidSIN(s) {
					t.Fatalf("invalid SIN %s", s)
				}
				if temp != (s[0] == '9') || s[0] == '0' || s[0] == '8' {
					t.Fatalf("temp=%v but got %s", temp, s)
				}
			}
		}
	}
	r, _ := SINs("1", 0, 1)
	if s := strings.Split(r.Copy, "\n")[1]; len(s) != 11 || s[3] != ' ' {
		t.Fatalf("spaced format %q", s)
	}
}

func TestMinify(t *testing.T) {
	cases := []struct{ in, lang, want string }{
		{"{\n  \"b\": 1.50,\n  \"a\": [1, 2]\n}", "json", `{"b":1.50,"a":[1,2]}`},
		{"function add(first, second) {\n  // sum\n  return first + second;\n}", "js", "function add(e,t){return e+t}"},
		{".box {\n  margin: 0px;\n  color: #ffffff;\n}", "css", ".box{margin:0;color:#fff}"},
		{"@media (max-width: 600px) {\n  a { color: red; }\n}", "css", "@media(max-width:600px){a{color:red}}"},
		{"<div class=\"x\">\n  <p>hi</p>\n</div>", "html", `<div class="x"><p>hi</p></div>`},
		{"<svg xmlns=\"http://www.w3.org/2000/svg\">\n  <rect width=\"10\" height=\"10\"/>\n</svg>", "svg", ""},
		{"<?xml version=\"1.0\"?>\n<a>\n  <b>1</b>\n</a>", "xml", ""},
	}
	for _, c := range cases {
		r, err := Minify(c.in, 0, false)
		if err != nil {
			t.Fatalf("%s: %v", c.lang, err)
		}
		if !strings.HasPrefix(r.Info, c.lang+" (auto)") {
			t.Fatalf("detected %q for %s", r.Info, c.lang)
		}
		if c.want != "" && r.Out != c.want {
			t.Fatalf("%s: got %q want %q", c.lang, r.Out, c.want)
		}
		if strings.Contains(r.Out, "\n") {
			t.Fatalf("%s: newline left in %q", c.lang, r.Out)
		}
	}
	r, _ := Minify("function add(first, second) { return first + second }", 2, true)
	if r.Out != "function add(first,second){return first+second}" {
		t.Fatalf("keep names: %q", r.Out)
	}
	if _, err := Minify("{\n  \"a\": 1,\n}", 1, false); err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("want line number in json error, got %v", err)
	}
	if _, err := Minify("function (", 2, false); err == nil {
		t.Fatal("want js parse error")
	}
}
