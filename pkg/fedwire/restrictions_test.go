package fedwire_test

import (
	"fmt"
	"math"
	"sync"
	"testing"

	"github.com/moov-io/base"
	"github.com/moov-io/fedwire20022/gen/admi_007_001_01"
	"github.com/moov-io/fedwire20022/pkg/fedwire"

	"github.com/stretchr/testify/require"
)

func TestValidateMultipleErrors(t *testing.T) {
	var errs base.ErrorList = base.ErrorList{}
	fedwire.AddError(&errs, "Max35Text", admi_007_001_01.Max35Text("B20230931145322200000057A11712044729M").Validate())
	require.Len(t, errs, 1)
	require.ErrorContains(t, errs.Err(), "Max35Text: B20230931145322200000057A11712044729M fails validation with length 37 > required maxLength 35")
}

func TestValidatePattern(t *testing.T) {
	pattern := `[0-9]{4}(((01|03|05|07|08|10|12)((0[1-9])|([1-2][0-9])|(3[0-1])))|((04|06|09|11)((0[1-9])|([1-2][0-9])|30))|((02)((0[1-9])|([1-2][0-9]))))((([0-1][0-9])|(2[0-3]))(([0-5][0-9])){2})[A-Z0-9]{11}.*`
	require.NoError(t, fedwire.ValidatePattern("20230713145322200000057A11712044729", pattern))
	require.Error(t, fedwire.ValidatePattern("20230931145322200000057A11712044729", pattern)) // invalid MMDD

	t.Run("anchored", func(t *testing.T) {
		// XSD patterns must match the whole value
		require.NoError(t, fedwire.ValidatePattern("123", `[0-9]{1,15}`))
		require.Error(t, fedwire.ValidatePattern("abc1", `[0-9]{1,15}`))
		require.Error(t, fedwire.ValidatePattern("12345678901234567890", `[0-9]{1,15}`))
		require.Error(t, fedwire.ValidatePattern("USDX", `[A-Z]{3,3}`))
		require.Error(t, fedwire.ValidatePattern("", `[A-Z]{3,3}`))

		// Alternatives are anchored as a group
		require.NoError(t, fedwire.ValidatePattern("CRED", `CRED|DEBT`))
		require.Error(t, fedwire.ValidatePattern("CREDX", `CRED|DEBT`))
		require.Error(t, fedwire.ValidatePattern("XDEBT", `CRED|DEBT`))
	})

	t.Run("concurrent", func(t *testing.T) {
		iterations := 1000

		var wg sync.WaitGroup
		wg.Add(iterations)

		for i := 0; i < iterations; i++ {
			go func(idx int) {
				wg.Done()

				patern := fmt.Sprintf("[0-9]{0,%d}", idx/5+1) // add/get regexes from cache
				require.NoError(t, fedwire.ValidatePattern("4", patern))
			}(i)
		}

		wg.Wait()
	})
}

func TestValidateEnumeration(t *testing.T) {
	enumVals := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"}
	require.NoError(t, fedwire.ValidateEnumeration("A", enumVals...))
	require.Error(t, fedwire.ValidateEnumeration("Z", enumVals...))
}

func TestValidateLength(t *testing.T) {
	length := 5
	require.NoError(t, fedwire.ValidateLength("abcde", length))
	require.Error(t, fedwire.ValidateLength("abcdef", length))
	require.NoError(t, fedwire.ValidateLength("abµde", length))
	require.Error(t, fedwire.ValidateLength("abµdef", length))
}

func TestValidateMinLength(t *testing.T) {
	minLength := 5
	require.NoError(t, fedwire.ValidateMinLength("abcde", minLength))
	require.Error(t, fedwire.ValidateMinLength("abcd", minLength))
	require.NoError(t, fedwire.ValidateMinLength("abµde", minLength))
	require.Error(t, fedwire.ValidateMinLength("abµd", minLength))
}

func TestValidateMaxLength(t *testing.T) {
	maxLength := 5
	require.NoError(t, fedwire.ValidateMaxLength("abcde", maxLength))
	require.Error(t, fedwire.ValidateMaxLength("abcdef", maxLength))
	require.NoError(t, fedwire.ValidateMaxLength("abµde", maxLength))
	require.Error(t, fedwire.ValidateMaxLength("abµdef", maxLength))
}

func TestValidateMinInclusive(t *testing.T) {
	minVal := 3
	require.NoError(t, fedwire.ValidateMinInclusive(3, minVal))
	require.NoError(t, fedwire.ValidateMinInclusive(5, minVal))
	require.Error(t, fedwire.ValidateMinInclusive(2, minVal))
}

func TestValidateMaxInclusive(t *testing.T) {
	maxVal := 3
	require.NoError(t, fedwire.ValidateMaxInclusive(3, maxVal))
	require.NoError(t, fedwire.ValidateMaxInclusive(2, maxVal))
	require.Error(t, fedwire.ValidateMaxInclusive(5, maxVal))
}

func TestValidateMinExclusive(t *testing.T) {
	minVal := 3.0
	require.Error(t, fedwire.ValidateMinExclusive(3.0, minVal))
	require.NoError(t, fedwire.ValidateMinExclusive(5.0, minVal))
	require.Error(t, fedwire.ValidateMinExclusive(2.0, minVal))
}

func TestValidateMaxExclusive(t *testing.T) {
	maxVal := 3
	require.Error(t, fedwire.ValidateMaxExclusive(3, maxVal))
	require.NoError(t, fedwire.ValidateMaxExclusive(2, maxVal))
	require.Error(t, fedwire.ValidateMaxExclusive(5, maxVal))
}

func TestValidateFractionDigits(t *testing.T) {
	maxVal := 5
	require.NoError(t, fedwire.ValidateFractionDigits("3.1415", maxVal))
	require.NoError(t, fedwire.ValidateFractionDigits("3.14159", maxVal))
	require.Error(t, fedwire.ValidateFractionDigits("3.141592", maxVal))
}

func TestValidateTotalDigits(t *testing.T) {
	maxVal := 5
	require.NoError(t, fedwire.ValidateTotalDigits("3.141", maxVal))
	require.NoError(t, fedwire.ValidateTotalDigits("3.1415", maxVal))
	require.Error(t, fedwire.ValidateTotalDigits("3.14159", maxVal))

	// The sign and leading zeros are not counted
	require.NoError(t, fedwire.ValidateTotalDigits("-3.1415", maxVal))
	require.NoError(t, fedwire.ValidateTotalDigits("0.1234", 4))
	require.Error(t, fedwire.ValidateTotalDigits("0.12345", 4))
}

func TestValidateFinite(t *testing.T) {
	require.NoError(t, fedwire.ValidateFinite(0))
	require.NoError(t, fedwire.ValidateFinite(-1.5))
	require.Error(t, fedwire.ValidateFinite(math.NaN()))
	require.Error(t, fedwire.ValidateFinite(math.Inf(1)))
	require.Error(t, fedwire.ValidateFinite(math.Inf(-1)))
}

func TestFormatDecimal(t *testing.T) {
	require.Equal(t, "100000000000000000000", fedwire.FormatDecimal(1e20))
	require.Equal(t, "1.25", fedwire.FormatDecimal(1.25))
	require.Equal(t, "0", fedwire.FormatDecimal(0))
	require.Error(t, fedwire.ValidateTotalDigits(fedwire.FormatDecimal(1e20), 18))
}

func TestValidateChoice(t *testing.T) {
	require.NoError(t, fedwire.ValidateChoice(1, "A", "B"))
	require.ErrorContains(t, fedwire.ValidateChoice(0, "A", "B"), "requires exactly one of (A, B), found 0")
	require.ErrorContains(t, fedwire.ValidateChoice(2, "A", "B"), "found 2")

	require.NoError(t, fedwire.ValidateChoiceAtLeastOne(1, "A", "B"))
	require.NoError(t, fedwire.ValidateChoiceAtLeastOne(3, "A", "B"))
	require.ErrorContains(t, fedwire.ValidateChoiceAtLeastOne(0, "A", "B"), "requires one or more of (A, B)")
}

func TestAddErrorNestedPath(t *testing.T) {
	var child base.ErrorList
	fedwire.AddError(&child, "GroupHeader93.MsgId", fedwire.ValidateMinLength("", 1))

	var parent base.ErrorList
	fedwire.AddError(&parent, "FIToFICustomerCreditTransferV08.GrpHdr", child)

	require.Len(t, parent, 1)
	require.ErrorContains(t, parent.Err(), "FIToFICustomerCreditTransferV08.GrpHdr: GroupHeader93.MsgId:  fails validation with length 0 < required minLength 1")
}

func TestValidateRestrictionMessages(t *testing.T) {
	require.ErrorContains(t, fedwire.ValidateMinLength("", 1), "length 0 < required minLength 1")
	require.ErrorContains(t, fedwire.ValidateMaxLength("abcdef", 5), "length 6 > required maxLength 5")
	require.ErrorContains(t, fedwire.ValidateMinInclusive(-5, 0), "-5 fails validation as it is < minInclusive 0")
	require.ErrorContains(t, fedwire.ValidateMaxInclusive(5, 3), "5 fails validation as it is > maxInclusive 3")
	require.ErrorContains(t, fedwire.ValidateMinExclusive(3.0, 3.0), "3 fails validation as it is <= minExclusive 3")
	require.ErrorContains(t, fedwire.ValidateMaxExclusive(3, 3), "3 fails validation as it is >= maxExclusive 3")
	require.ErrorContains(t, fedwire.ValidateFractionDigits("3.141592", 5), "length 6 > required fractionDigits 5")
	require.ErrorContains(t, fedwire.ValidateTotalDigits("123456", 5), "length 6 > required totalDigits 5")
}

func TestValidateOccurs(t *testing.T) {
	require.NoError(t, fedwire.ValidateMinOccurs(1, 1))
	require.NoError(t, fedwire.ValidateMinOccurs(2, 1))
	require.ErrorContains(t, fedwire.ValidateMinOccurs(0, 1), "requires at least 1 occurrence(s), found 0")

	require.NoError(t, fedwire.ValidateMaxOccurs(0, 7))
	require.NoError(t, fedwire.ValidateMaxOccurs(7, 7))
	require.ErrorContains(t, fedwire.ValidateMaxOccurs(8, 7), "allows at most 7 occurrence(s), found 8")
}
