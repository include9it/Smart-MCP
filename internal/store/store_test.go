package store

import "testing"

func TestSmartStoreFiltersWithoutNoise(t *testing.T) {
	s := NewSmartToolStore()
	s.Register(ToolDescriptor{
		Name:        "dev__git_diff",
		ServerID:    "dev",
		Description: "Show git diff for programming repository",
		Domains:     []string{"programming", "vcs"},
		Tags:        []string{"git", "code"},
	})
	s.Register(ToolDescriptor{
		Name:        "dev__go_test",
		ServerID:    "dev",
		Description: "Run Go unit tests",
		Domains:     []string{"programming", "testing"},
		Tags:        []string{"go", "test", "code"},
	})
	s.Register(ToolDescriptor{
		Name:        "sci__orbital_mechanics",
		ServerID:    "sci",
		Description: "Simulate orbital trajectory and gravity",
		Domains:     []string{"physics", "space"},
		Tags:        []string{"gravity", "orbit"},
	})

	prog := s.Discover("code git", "programming", 10)
	if len(prog) != 2 {
		t.Fatalf("expected 2 programming tools, got %d", len(prog))
	}
	for _, tool := range prog {
		if tool.Name == "sci__orbital_mechanics" {
			t.Fatalf("physics tool leaked into programming query")
		}
	}

	phys := s.Discover("", "physics", 10)
	if len(phys) != 1 || phys[0].Name != "sci__orbital_mechanics" {
		t.Fatalf("expected only sci__orbital_mechanics, got %+v", phys)
	}
}

func TestToolBasketIsolation(t *testing.T) {
	b := NewToolBasket("agent-coder")
	b.Add(ToolDescriptor{Name: "dev__git_diff", Description: "Git diff"})

	if !b.Has("dev__git_diff") {
		t.Fatal("expected tool to be pinned in basket")
	}
	if b.Has("sci__orbital_mechanics") {
		t.Fatal("unexpected tool in basket")
	}
	if len(b.ActiveSchemas()) != 1 {
		t.Fatalf("expected 1 active schema, got %d", len(b.ActiveSchemas()))
	}

	b.Clear()
	if b.Len() != 0 {
		t.Fatalf("expected empty basket after Clear, got %d", b.Len())
	}
}
