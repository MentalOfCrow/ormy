// Command deadcode is built by TestLinkerDropsUnusedMethods, which looks for probe's methods in
// the binary. It is never run; it only has to reach the parts of ormy that a real program uses.
package main

import (
	"fmt"

	"github.com/ormy-go/ormy"
	"github.com/ormy-go/ormy/migrator"
	"github.com/ormy-go/ormy/utils/tests"
)

type probe struct{}

//go:noinline
func (probe) Called() string { return "called" }

//go:noinline
func (probe) NeverCalled() string { return "never called" }

type dialector struct{ tests.DummyDialector }

func (d dialector) Migrator(db *ormy.DB) ormy.Migrator {
	return migrator.Migrator{Config: migrator.Config{DB: db, Dialector: d}}
}

type owner struct {
	ID   uint
	Name string
	Pets []pet
}

type pet struct {
	ID      uint
	OwnerID uint
}

func main() {
	// Printing the value makes probe a type whose methods reflection could reach.
	fmt.Println(probe{}, probe{}.Called())

	db, err := ormy.Open(dialector{})
	if err != nil {
		panic(err)
	}
	var owners []owner
	fmt.Println(
		db.AutoMigrate(&owner{}, &pet{}),
		db.Create(&owner{Name: "a", Pets: []pet{{}}}).Error,
		db.Preload("Pets").Joins("Pets").Where("name = ?", "a").Find(&owners).Error,
		db.Model(&owner{ID: 1}).Updates(owner{Name: "b"}).Error,
		db.Save(&owner{ID: 1}).Error,
		db.Delete(&owner{ID: 1}).Error,
		db.Model(&owner{ID: 1}).Association("Pets").Clear(),
	)
}
