package schema_test

import (
	"reflect"
	"sync"
	"testing"

	"github.com/ormy-go/ormy"
	"github.com/ormy-go/ormy/schema"
)

type UserWithCallback struct{}

func (UserWithCallback) BeforeSave(*ormy.DB) error {
	return nil
}

func (UserWithCallback) AfterCreate(*ormy.DB) error {
	return nil
}

func TestCallback(t *testing.T) {
	user, err := schema.Parse(&UserWithCallback{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatalf("failed to parse user with callback, got error %v", err)
	}

	for _, str := range []string{"BeforeSave", "AfterCreate"} {
		if !reflect.Indirect(reflect.ValueOf(user)).FieldByName(str).Interface().(bool) {
			t.Errorf("%v should be true", str)
		}
	}

	for _, str := range []string{"BeforeCreate", "BeforeUpdate", "AfterUpdate", "AfterSave", "BeforeDelete", "AfterDelete", "AfterFind"} {
		if reflect.Indirect(reflect.ValueOf(user)).FieldByName(str).Interface().(bool) {
			t.Errorf("%v should be false", str)
		}
	}
}

type modelWithAllHooks struct{}

func (modelWithAllHooks) BeforeCreate(*ormy.DB) error { return nil }
func (modelWithAllHooks) AfterCreate(*ormy.DB) error  { return nil }
func (modelWithAllHooks) BeforeUpdate(*ormy.DB) error { return nil }
func (modelWithAllHooks) AfterUpdate(*ormy.DB) error  { return nil }
func (modelWithAllHooks) BeforeSave(*ormy.DB) error   { return nil }
func (modelWithAllHooks) AfterSave(*ormy.DB) error    { return nil }
func (modelWithAllHooks) BeforeDelete(*ormy.DB) error { return nil }
func (modelWithAllHooks) AfterDelete(*ormy.DB) error  { return nil }
func (modelWithAllHooks) AfterFind(*ormy.DB) error    { return nil }

func TestCallbackFindsEveryHook(t *testing.T) {
	s, err := schema.Parse(&modelWithAllHooks{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatalf("failed to parse model with all hooks, got error %v", err)
	}

	for name, found := range map[string]bool{
		"BeforeCreate": s.BeforeCreate, "AfterCreate": s.AfterCreate,
		"BeforeUpdate": s.BeforeUpdate, "AfterUpdate": s.AfterUpdate,
		"BeforeSave": s.BeforeSave, "AfterSave": s.AfterSave,
		"BeforeDelete": s.BeforeDelete, "AfterDelete": s.AfterDelete,
		"AfterFind": s.AfterFind,
	} {
		if !found {
			t.Errorf("%v should be true", name)
		}
	}
}
