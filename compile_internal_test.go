package type_walk

import (
	"reflect"
	"testing"
)

// After a successful compile, the thread-safe compiler must publish the entry to its lock-free map so later lookups
// don't take the mutex.
func TestThreadSafeCompilerPublishesCompiledFn(t *testing.T) {
	r := NewRegister[int]()
	RegisterCompileIntFn(r, func(reflect.Type) WalkFn[int, int] {
		return func(int, Int) error { return nil }
	})
	c := newThreadSafeCompiler(r)
	typ := reflectType[int]()
	if _, err := c.getEntry(typ); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.entries.Load(typ); !ok {
		t.Fatal("compiled entry was not stored in the lock-free map")
	}
}
