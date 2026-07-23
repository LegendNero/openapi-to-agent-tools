package transform

import "testing"

func TestNameFromOperationID(t *testing.T) {
	used := map[string]struct{}{}
	n := NameFor("GET", "/customers/{id}", "get_customer", used)
	if n != "get.customer" {
		t.Fatalf("got %s", n)
	}
	used2 := map[string]struct{}{}
	n2 := NameFor("GET", "/pets", "listPets", used2)
	if n2 != "list.pets" {
		t.Fatalf("camelCase got %s", n2)
	}
}

func TestNameFromPath(t *testing.T) {
	used := map[string]struct{}{}
	n := NameFor("GET", "/customers/{customer_id}", "", used)
	if n != "get.customers.customer_id" {
		t.Fatalf("got %s", n)
	}
}

func TestNameCollision(t *testing.T) {
	used := map[string]struct{}{}
	a := NameFor("GET", "/a", "same", used)
	b := NameFor("POST", "/b", "same", used)
	if a == b {
		t.Fatalf("expected unique names, both %s", a)
	}
	if len(b) > 64 {
		t.Fatalf("too long: %s", b)
	}
}

func TestNameSanitize(t *testing.T) {
	used := map[string]struct{}{}
	n := NameFor("GET", "/Foo/Bar!", "Get-User-Info", used)
	for _, r := range n {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '_'
		if !ok {
			t.Fatalf("invalid char in %s", n)
		}
	}
}
