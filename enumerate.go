package vulkan

// maxEnumerateAttempts bounds how often an enumeration is restarted when the
// number of available items keeps changing between the two calls.
const maxEnumerateAttempts = 16

// enumerateVk runs the Vulkan "query the count, then fetch the items" idiom.
//
// If the number of items grows between the two calls the implementation
// returns VK_INCOMPLETE; the whole query is then restarted. prepare, if not
// nil, initializes each element (typically its sType) before it is filled in.
// The result is nil when there are no items. N is the count type, which is
// uint32_t for most functions and size_t for those returning raw data.
func enumerateVk[T any, N ~uint32 | ~uint64](operation, what string, prepare func(*T), call func(count *N, items *T) Result) ([]T, error) {
	for attempt := 0; attempt < maxEnumerateAttempts; attempt++ {
		var count N
		if result := call(&count, nil); result != Success {
			return nil, NewVulkanError(result, operation, "failed to get the number of "+what)
		}
		if count == 0 {
			return nil, nil
		}

		items := make([]T, count)
		if prepare != nil {
			for i := range items {
				prepare(&items[i])
			}
		}

		result := call(&count, &items[0])
		if result == Incomplete {
			continue
		}
		if result != Success {
			return nil, NewVulkanError(result, operation, "failed to get "+what)
		}
		return items[:count], nil
	}
	return nil, NewVulkanError(Incomplete, operation, "the number of "+what+" kept changing")
}
