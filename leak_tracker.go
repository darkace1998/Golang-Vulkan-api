package vulkan

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"
)

// LeakTracker is a utility to track Vulkan resource allocations and detect leaks.
type LeakTracker struct {
	mu        sync.Mutex
	resources map[string]string
	// children maps a pool-like parent to the resources that are released
	// implicitly together with it (e.g. command buffers of a command pool).
	children map[string]map[string]struct{}
	parents  map[string]string
	enabled  atomic.Bool
}

var globalTracker = &LeakTracker{
	resources: make(map[string]string),
	children:  make(map[string]map[string]struct{}),
	parents:   make(map[string]string),
}

// EnableLeakTracker turns on tracking of Vulkan object allocations.
func EnableLeakTracker() {
	globalTracker.enabled.Store(true)
}

// DisableLeakTracker turns off tracking of Vulkan object allocations.
func DisableLeakTracker() {
	globalTracker.enabled.Store(false)
}

// ClearLeaks resets the current list of tracked allocations.
func ClearLeaks() {
	globalTracker.mu.Lock()
	defer globalTracker.mu.Unlock()
	globalTracker.resources = make(map[string]string)
	globalTracker.children = make(map[string]map[string]struct{})
	globalTracker.parents = make(map[string]string)
}

func resourceKey(resourceType string, handle unsafe.Pointer) string {
	return fmt.Sprintf("%s:%p", resourceType, handle)
}

func trackResource(resourceType string, handle unsafe.Pointer) {
	trackChildResource(resourceType, handle, "", nil)
}

// trackChildResource records a resource that Vulkan frees implicitly when its
// parent is destroyed, so that untracking the parent also untracks it.
func trackChildResource(resourceType string, handle unsafe.Pointer, parentType string, parent unsafe.Pointer) {
	if !globalTracker.enabled.Load() || handle == nil {
		return
	}

	buf := make([]byte, 4096)
	n := runtime.Stack(buf, false)
	stack := string(buf[:n])

	globalTracker.mu.Lock()
	defer globalTracker.mu.Unlock()

	key := resourceKey(resourceType, handle)
	globalTracker.resources[key] = stack
	if parent != nil {
		parentKey := resourceKey(parentType, parent)
		if globalTracker.children[parentKey] == nil {
			globalTracker.children[parentKey] = make(map[string]struct{})
		}
		globalTracker.children[parentKey][key] = struct{}{}
		globalTracker.parents[key] = parentKey
	}
}

// untrackResource must be called before the handle is destroyed: once Vulkan
// has released it, another goroutine may be handed the same handle value for
// a new object, whose tracking entry would then be removed by mistake.
func untrackResource(resourceType string, handle unsafe.Pointer) {
	// Untrack even when tracking is disabled: a resource tracked while the
	// tracker was enabled must not be reported as leaked if it is destroyed
	// while the tracker is disabled.
	if handle == nil {
		return
	}

	globalTracker.mu.Lock()
	defer globalTracker.mu.Unlock()

	key := resourceKey(resourceType, handle)
	delete(globalTracker.resources, key)

	if parentKey, ok := globalTracker.parents[key]; ok {
		delete(globalTracker.parents, key)
		delete(globalTracker.children[parentKey], key)
		if len(globalTracker.children[parentKey]) == 0 {
			delete(globalTracker.children, parentKey)
		}
	}
	for child := range globalTracker.children[key] {
		delete(globalTracker.resources, child)
		delete(globalTracker.parents, child)
	}
	delete(globalTracker.children, key)
}

// ReportLeaks returns a formatted string containing information about any un-freed resources.
func ReportLeaks() string {
	globalTracker.mu.Lock()
	defer globalTracker.mu.Unlock()

	if len(globalTracker.resources) == 0 {
		return "No resource leaks detected."
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Detected %d potential resource leaks:\n", len(globalTracker.resources))

	for key, stack := range globalTracker.resources {
		fmt.Fprintf(&sb, "\n--- Leak: %s ---\n", key)
		sb.WriteString(stack)
	}

	return sb.String()
}
