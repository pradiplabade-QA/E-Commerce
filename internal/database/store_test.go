package database

import "testing"

func TestInitSeedsDefaultUsersAndProducts(t *testing.T) {
	Init()
	if DB == nil {
		t.Fatal("expected DB to be initialized")
	}
	if len(DB.Users) == 0 {
		t.Fatal("expected seeded users")
	}
	if len(DB.Products) == 0 {
		t.Fatal("expected seeded products")
	}
}
