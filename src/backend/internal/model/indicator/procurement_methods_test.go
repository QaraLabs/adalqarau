package indicator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDirectAwardTradeMethods(t *testing.T) {
	assert.Equal(t, []string{
		"Из одного источника путем прямого заключения договора",
		"Из одного источника путем прямого заключения договора (не ГЗ)",
		"Из одного источника путем прямого заключения договора по питанию обучающихся",
	}, DirectAwardTradeMethods())
}
