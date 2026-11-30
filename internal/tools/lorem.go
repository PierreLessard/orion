package tools

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
)

var loremWords = strings.Fields(`lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor
incididunt ut labore et dolore magna aliqua enim ad minim veniam quis nostrud exercitation ullamco laboris
nisi aliquip ex ea commodo consequat duis aute irure in reprehenderit voluptate velit esse cillum fugiat
nulla pariatur excepteur sint occaecat cupidatat non proident sunt culpa qui officia deserunt mollit anim
id est laborum curabitur pretium tincidunt lacus nulla gravida orci a odio nullam varius turpis porta
molestie sapien felis pellentesque morbi integer vitae libero ac risus semper ultricies vivamus mattis`)

var (
	firstNames = strings.Fields("Ada Alan Grace Linus Margaret Ken Barbara Dennis Radia Edsger Frances Donald Hedy John Katherine Tim Sophie Niklaus Joan Guido Yukihiro Rob Anders Bjarne Lise Mei Omar Priya Mateo Zoe")
	lastNames  = strings.Fields("Lovelace Turing Hopper Torvalds Hamilton Thompson Liskov Ritchie Perlman Dijkstra Allen Knuth Lamarr Backus Johnson Berners-Lee Wilson Wirth Clarke Rossum Matsumoto Pike Hejlsberg Stroustrup Meitner Chen Haddad Raman Silva Martin")
	domains    = strings.Fields("example.com example.org example.net test.dev mail.test")
	titleWords = strings.Fields("Building Scaling Understanding Debugging Shipping Rethinking Designing Testing Measuring Taming Modern Practical Distributed Reliable Simple Fast Secure Small Hidden Better Systems Interfaces Pipelines Caches Queues Services Teams Tools Habits Patterns")
)

func pick[T any](r *rand.Rand, s []T) T { return s[r.IntN(len(s))] }

func sentence(r *rand.Rand) string {
	n := 6 + r.IntN(10)
	w := make([]string, n)
	for i := range w {
		w[i] = pick(r, loremWords)
	}
	if n > 8 {
		w[n/2] += ","
	}
	s := strings.Join(w, " ")
	return strings.ToUpper(s[:1]) + s[1:] + "."
}

func paragraph(r *rand.Rand) string {
	n := 3 + r.IntN(4)
	s := make([]string, n)
	for i := range s {
		s[i] = sentence(r)
	}
	return strings.Join(s, " ")
}

// Lorem kinds, in option order.
var LoremKinds = []string{"paragraphs", "sentences", "words", "names", "emails", "urls", "titles", "usernames"}

// Lorem generates count items of the given kind. Starts with "Lorem ipsum" for text kinds.
func Lorem(countStr string, kind int, asJSON bool, seed uint64) (Result, error) {
	count := 3
	if s := strings.TrimSpace(countStr); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return Result{}, fmt.Errorf("count must be a positive number")
		}
		count = min(n, 10000)
	}
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	items := make([]string, count)
	for i := range items {
		first, last := pick(r, firstNames), pick(r, lastNames)
		switch kind {
		case 0:
			items[i] = paragraph(r)
		case 1:
			items[i] = sentence(r)
		case 2:
			items[i] = pick(r, loremWords)
		case 3:
			items[i] = first + " " + last
		case 4:
			items[i] = strings.ToLower(first+"."+strings.ReplaceAll(last, "-", "")) + "@" + pick(r, domains)
		case 5:
			slug := strings.ToLower(pick(r, titleWords) + "-" + pick(r, titleWords))
			items[i] = "https://" + pick(r, domains) + "/" + slug
		case 6:
			items[i] = pick(r, titleWords) + " " + pick(r, titleWords) + " " + pick(r, titleWords)
		case 7:
			items[i] = strings.ToLower(first[:1]+strings.ReplaceAll(last, "-", "")) + strconv.Itoa(r.IntN(100))
		}
	}
	if kind <= 1 && len(items) > 0 {
		items[0] = "Lorem ipsum dolor sit amet, " + strings.ToLower(items[0][:1]) + items[0][1:]
	}
	if asJSON {
		arr := make([]any, len(items))
		for i, s := range items {
			arr[i] = s
		}
		return R(EncodeJSON(arr, "  ")), nil
	}
	sep := "\n"
	switch kind {
	case 0:
		sep = "\n\n"
	case 1, 2:
		sep = " "
	}
	return R(strings.Join(items, sep)), nil
}
