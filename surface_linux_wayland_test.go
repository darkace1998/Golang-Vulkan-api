//go:build linux && !vk_headless && !vk_no_wayland

package vulkan

import "testing"

func TestCreateWaylandSurfaceKHRValidation(t *testing.T) {
	if _, err := CreateWaylandSurfaceKHR(nil, &WaylandSurfaceCreateInfoKHR{}); !isValidationError(err) {
		t.Errorf("nil instance: err = %v", err)
	}
	for _, info := range []*WaylandSurfaceCreateInfoKHR{
		nil,
		{Surface: fakeHandle()},
		{Display: fakeHandle()},
	} {
		if _, err := CreateWaylandSurfaceKHR(Instance(fakeHandle()), info); !isValidationError(err) {
			t.Errorf("%+v: err = %v, want a validation error", info, err)
		}
	}
}
