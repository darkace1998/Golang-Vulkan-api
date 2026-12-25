//go:build darwin

package vulkan

import "testing"

func TestCreateMetalSurfaceEXTValidation(t *testing.T) {
	if _, err := CreateMetalSurfaceEXT(nil, &MetalSurfaceCreateInfoEXT{}); !isValidationError(err) {
		t.Errorf("nil instance: err = %v", err)
	}
	for _, info := range []*MetalSurfaceCreateInfoEXT{
		nil,
		{},
	} {
		if _, err := CreateMetalSurfaceEXT(Instance(fakeHandle()), info); !isValidationError(err) {
			t.Errorf("%+v: err = %v, want a validation error", info, err)
		}
	}
}
