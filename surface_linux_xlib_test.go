//go:build linux && !vk_headless && !vk_no_xlib

package vulkan

import "testing"

func TestCreateXlibSurfaceKHRValidation(t *testing.T) {
	if _, err := CreateXlibSurfaceKHR(nil, &XlibSurfaceCreateInfoKHR{}); !isValidationError(err) {
		t.Errorf("nil instance: err = %v", err)
	}
	for _, info := range []*XlibSurfaceCreateInfoKHR{
		nil,
		{Window: 1},
	} {
		if _, err := CreateXlibSurfaceKHR(Instance(fakeHandle()), info); !isValidationError(err) {
			t.Errorf("%+v: err = %v, want a validation error", info, err)
		}
	}
}
