// Copyright IBM Corp. 2022, 2026
// SPDX-License-Identifier: MPL-2.0

package listvalidator

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ validator.List = uniqueValuesValidator{}
var _ function.ListParameterValidator = uniqueValuesValidator{}

type uniqueValuesValidator struct{}

func (v uniqueValuesValidator) Description(_ context.Context) string {
	return "all values must be unique"
}

func (v uniqueValuesValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v uniqueValuesValidator) ValidateList(ctx context.Context, req validator.ListRequest, resp *validator.ListResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	elements := req.ConfigValue.Elements()
	fullyKnown := fullyKnownElements(ctx, elements)

	for indexOuter, elementOuter := range elements {
		// Only evaluate fully known values for duplicates.
		if !fullyKnown[indexOuter] {
			continue
		}

		for indexInner := indexOuter + 1; indexInner < len(elements); indexInner++ {
			elementInner := elements[indexInner]

			if !fullyKnown[indexInner] {
				continue
			}

			if !elementInner.Equal(elementOuter) {
				continue
			}

			resp.Diagnostics.AddAttributeError(
				req.Path,
				"Duplicate List Value",
				fmt.Sprintf("This attribute contains duplicate values of: %s", elementInner),
			)
		}
	}
}

func (v uniqueValuesValidator) ValidateParameterList(ctx context.Context, req function.ListParameterValidatorRequest, resp *function.ListParameterValidatorResponse) {
	if req.Value.IsNull() || req.Value.IsUnknown() {
		return
	}

	elements := req.Value.Elements()
	fullyKnown := fullyKnownElements(ctx, elements)

	for indexOuter, elementOuter := range elements {
		// Only evaluate fully known values for duplicates.
		if !fullyKnown[indexOuter] {
			continue
		}

		for indexInner := indexOuter + 1; indexInner < len(elements); indexInner++ {
			elementInner := elements[indexInner]

			if !fullyKnown[indexInner] {
				continue
			}

			if !elementInner.Equal(elementOuter) {
				continue
			}

			resp.Error = function.ConcatFuncErrors(
				resp.Error,
				function.NewArgumentFuncError(
					req.ArgumentPosition,
					fmt.Sprintf("Duplicate List Value: This attribute contains duplicate values of: %s", elementInner),
				),
			)
		}
	}
}

// fullyKnownElements returns, for each element, whether it is fully known.
func fullyKnownElements(ctx context.Context, elements []attr.Value) []bool {
	result := make([]bool, len(elements))

	for index, element := range elements {
		result[index] = isFullyKnown(ctx, element)
	}

	return result
}

// isFullyKnown returns true if the value and every value nested within it,
// such as object attributes or collection elements, are known. Two values that
// contain unknown values cannot be determined to be equal before apply.
func isFullyKnown(ctx context.Context, value attr.Value) bool {
	if value.IsUnknown() {
		return false
	}

	tfValue, err := value.ToTerraformValue(ctx)

	if err != nil {
		return false
	}

	return tfValue.IsFullyKnown()
}

// UniqueValues returns a validator which ensures that any configured list
// only contains unique values. This is similar to using a set attribute type
// which inherently validates unique values, but with list ordering semantics.
// Null (unconfigured) and unknown (known after apply) values are skipped.
// Elements that contain unknown values, such as an object with an unknown
// attribute, are not compared with other elements.
func UniqueValues() uniqueValuesValidator {
	return uniqueValuesValidator{}
}
