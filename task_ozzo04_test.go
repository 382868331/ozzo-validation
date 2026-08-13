package validation

// This file is a task-specific regression test for bug diagnosi_ozzo_004.
// Target phenomenon: Each passes a copied value (from Elem().Interface()) to
// rules when validating pointers; structs containing a private mutex get
// copied, and rules cannot handle the pointer type.
// Hidden verification direction: when validating []*T, the rule must receive
// the original *T address; also run copylocks-related behavior checks.

import (
	"sync"
	"testing"
)

// mutexedTaskOZZ04 simulates a protobuf-style struct that contains a private
// mutex, so copying it is the classic "copylocks" anti-pattern.
type mutexedTaskOZZ04 struct {
	mu   sync.Mutex
	name string
}

func TestTaskOZZ04PointerIdentity(t *testing.T) {
	s := "hello"
	var got interface{}
	err := Each(By(func(v interface{}) error {
		got = v
		return nil
	})).Validate([]*string{&s})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ptr, ok := got.(*string)
	if !ok {
		t.Fatalf("By received %T, want *string (the original pointer)", got)
	}
	if ptr != &s {
		t.Fatalf("By received pointer %p, want original pointer %p: a copy of the value was passed instead of the pointer", ptr, &s)
	}
}

func TestTaskOZZ04MutexStructPointer(t *testing.T) {
	obj := &mutexedTaskOZZ04{name: "before"}
	var got interface{}
	err := Each(By(func(v interface{}) error {
		got = v
		return nil
	})).Validate([]*mutexedTaskOZZ04{obj})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ptr, ok := got.(*mutexedTaskOZZ04)
	if !ok {
		t.Fatalf("By received %T, want *mutexedTaskOZZ04: struct with private mutex was copied", got)
	}
	if ptr != obj {
		t.Fatalf("struct with private mutex was copied: received %p, want %p", ptr, obj)
	}
}

func TestTaskOZZ04MutexStructMutation(t *testing.T) {
	obj := &mutexedTaskOZZ04{name: "before"}
	err := Each(By(func(v interface{}) error {
		v.(*mutexedTaskOZZ04).name = "after"
		return nil
	})).Validate([]*mutexedTaskOZZ04{obj})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if obj.name != "after" {
		t.Fatalf("mutation did not reach original object: got name %q, want %q (rule received a value copy)", obj.name, "after")
	}
}
