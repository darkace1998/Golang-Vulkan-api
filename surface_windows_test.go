//go:build windows

package vulkan

import "testing"

func TestCreateWin32SurfaceKHRValidation(t *testing.T) {
	if _, err := CreateWin32SurfaceKHR(nil, &Win32SurfaceCreateInfoKHR{}); !isValidationError(err) {
		t.Errorf("nil instance: err = %v", err)
	}
	for _, info := range []*Win32SurfaceCreateInfoKHR{
		nil,
		{Hwnd: fakeHandle()},
		{Hinstance: fakeHandle()},
	} {
		if _, err := CreateWin32SurfaceKHR(Instance(fakeHandle()), info); !isValidationError(err) {
			t.Errorf("%+v: err = %v, want a validation error", info, err)
		}
	}
}
