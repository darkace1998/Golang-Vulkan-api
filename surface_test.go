package vulkan

import "testing"

func TestDestroySurfaceIgnoresNil(t *testing.T) {
	DestroySurface(nil, Surface(fakeHandle()))
	DestroySurface(Instance(fakeHandle()), nil)
}

func TestSurfaceQueriesValidation(t *testing.T) {
	physicalDevice, surface := PhysicalDevice(fakeHandle()), Surface(fakeHandle())
	if _, err := GetPhysicalDeviceSurfaceFormats(nil, surface); !isValidationError(err) {
		t.Errorf("nil physical device: err = %v", err)
	}
	if _, err := GetPhysicalDeviceSurfaceFormats(physicalDevice, nil); !isValidationError(err) {
		t.Errorf("nil surface: err = %v", err)
	}
	if _, err := GetPhysicalDeviceSurfacePresentModes(physicalDevice, nil); !isValidationError(err) {
		t.Errorf("nil surface: err = %v", err)
	}
}
