// Hidden regression test for bugfix_ozzo_003 (issue #147).
// Errors map 含 nil 值时 Error() 不应 panic，且只输出有效项。
package validation

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTaskOZZ03ErrorsErrorWithNil(t *testing.T) {
	errs := Errors{
		"A": errors.New("A1"),
		"B": nil,
		"C": errors.New("C1"),
	}
	assert.NotPanics(t, func() {
		_ = errs.Error()
	})
	assert.Equal(t, "A: A1; C: C1.", errs.Error())
}
