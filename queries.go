package vulkan

/*
#include <vulkan/vulkan.h>
#include <stdlib.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// ============================================================================
// Query Pool Types
// ============================================================================

// QueryType represents the type of queries managed by a query pool
type QueryType uint32

const (
	QueryTypeOcclusion          QueryType = C.VK_QUERY_TYPE_OCCLUSION
	QueryTypePipelineStatistics QueryType = C.VK_QUERY_TYPE_PIPELINE_STATISTICS
	QueryTypeTimestamp          QueryType = C.VK_QUERY_TYPE_TIMESTAMP

	// QueryTypeResultStatusOnlyKHR queries only report whether a video coding
	// operation succeeded (see QueryResultWithStatusKHR). They require
	// QueryPoolCreateInfo.VideoProfile.
	QueryTypeResultStatusOnlyKHR QueryType = C.VK_QUERY_TYPE_RESULT_STATUS_ONLY_KHR

	// QueryTypeVideoEncodeFeedbackKHR queries report where in the buffer the
	// encoded data is and how large it is. They require
	// QueryPoolCreateInfo.VideoProfile and VideoEncodeFeedback.
	QueryTypeVideoEncodeFeedbackKHR QueryType = C.VK_QUERY_TYPE_VIDEO_ENCODE_FEEDBACK_KHR
)

// QueryPoolCreateFlags represents query pool creation flags
type QueryPoolCreateFlags uint32

// QueryPoolCreateInfo contains query pool creation parameters
type QueryPoolCreateInfo struct {
	Flags              QueryPoolCreateFlags
	QueryType          QueryType
	QueryCount         uint32
	PipelineStatistics QueryPipelineStatisticFlags

	// VideoProfile is the profile of the video session the queries are used
	// with. It is required for the video query types.
	VideoProfile *VideoProfileInfo

	// VideoEncodeFeedback selects the values each
	// QueryTypeVideoEncodeFeedbackKHR query writes, in the order of the bits.
	VideoEncodeFeedback VideoEncodeFeedbackFlags
}

// QueryResultStatusKHR is the status that QueryResultWithStatusKHR adds to the
// results of a query. Negative values are errors.
type QueryResultStatusKHR int32

const (
	QueryResultStatusErrorKHR                            QueryResultStatusKHR = C.VK_QUERY_RESULT_STATUS_ERROR_KHR
	QueryResultStatusNotReadyKHR                         QueryResultStatusKHR = C.VK_QUERY_RESULT_STATUS_NOT_READY_KHR
	QueryResultStatusCompleteKHR                         QueryResultStatusKHR = C.VK_QUERY_RESULT_STATUS_COMPLETE_KHR
	QueryResultStatusInsufficientBitstreamBufferRangeKHR QueryResultStatusKHR = C.VK_QUERY_RESULT_STATUS_INSUFFICIENT_BITSTREAM_BUFFER_RANGE_KHR
)

// QueryResultFlags represents query result retrieval flags
type QueryResultFlags uint32

const (
	QueryResult64Bit            QueryResultFlags = C.VK_QUERY_RESULT_64_BIT
	QueryResultWait             QueryResultFlags = C.VK_QUERY_RESULT_WAIT_BIT
	QueryResultWithAvailability QueryResultFlags = C.VK_QUERY_RESULT_WITH_AVAILABILITY_BIT
	QueryResultPartial          QueryResultFlags = C.VK_QUERY_RESULT_PARTIAL_BIT
	QueryResultWithStatusKHR    QueryResultFlags = 0x00000010 // VK_QUERY_RESULT_WITH_STATUS_BIT_KHR
)

// ============================================================================
// Query Pool Functions
// ============================================================================

// buildCQueryPoolCreateInfo converts createInfo; the video structs it chains are
// pinned.
func buildCQueryPoolCreateInfo(createInfo *QueryPoolCreateInfo, pinner *runtime.Pinner) (C.VkQueryPoolCreateInfo, error) {
	var c C.VkQueryPoolCreateInfo
	c.sType = C.VK_STRUCTURE_TYPE_QUERY_POOL_CREATE_INFO
	c.flags = C.VkQueryPoolCreateFlags(createInfo.Flags)
	c.queryType = C.VkQueryType(createInfo.QueryType)
	c.queryCount = C.uint32_t(createInfo.QueryCount)
	c.pipelineStatistics = C.VkQueryPipelineStatisticFlags(createInfo.PipelineStatistics)

	if createInfo.VideoProfile != nil {
		cProfile := newPinned[C.VkVideoProfileInfoKHR](pinner)
		if err := buildCVideoProfile(createInfo.VideoProfile, pinner, cProfile); err != nil {
			return c, err
		}
		c.pNext = unsafe.Pointer(cProfile)
	} else if createInfo.QueryType == QueryTypeVideoEncodeFeedbackKHR {
		return c, NewValidationError("createInfo.VideoProfile", "is required for video encode feedback queries")
	}
	if createInfo.QueryType == QueryTypeVideoEncodeFeedbackKHR {
		if createInfo.VideoEncodeFeedback == 0 {
			return c, NewValidationError("createInfo.VideoEncodeFeedback", "must select at least one value")
		}
		cFeedback := newPinned[C.VkQueryPoolVideoEncodeFeedbackCreateInfoKHR](pinner)
		cFeedback.sType = C.VK_STRUCTURE_TYPE_QUERY_POOL_VIDEO_ENCODE_FEEDBACK_CREATE_INFO_KHR
		cFeedback.pNext = c.pNext
		cFeedback.encodeFeedbackFlags = C.VkVideoEncodeFeedbackFlagsKHR(createInfo.VideoEncodeFeedback)
		c.pNext = unsafe.Pointer(cFeedback)
	}
	return c, nil
}

// CreateQueryPool creates a query pool for managing a number of queries
func CreateQueryPool(device Device, createInfo *QueryPoolCreateInfo) (QueryPool, error) {
	if device == nil {
		return nil, NewValidationError("device", "cannot be nil")
	}
	if createInfo == nil {
		return nil, NewValidationError("createInfo", "cannot be nil")
	}
	if createInfo.QueryCount == 0 {
		return nil, NewValidationError("createInfo.QueryCount", "must be greater than 0")
	}

	var pinner runtime.Pinner
	defer pinner.Unpin()
	cCreateInfo, err := buildCQueryPoolCreateInfo(createInfo, &pinner)
	if err != nil {
		return nil, err
	}

	var queryPool C.VkQueryPool
	result := Result(C.vkCreateQueryPool(C.VkDevice(device), &cCreateInfo, nil, &queryPool))
	if result != Success {
		return nil, NewVulkanError(result, "CreateQueryPool", "failed to create query pool")
	}

	trackResource("QueryPool", unsafe.Pointer(queryPool))
	return QueryPool(queryPool), nil
}

// DestroyQueryPool destroys a query pool
func DestroyQueryPool(device Device, queryPool QueryPool) {
	if device == nil || queryPool == nil {
		return
	}
	untrackResource("QueryPool", unsafe.Pointer(queryPool))
	C.vkDestroyQueryPool(C.VkDevice(device), C.VkQueryPool(queryPool), nil)
}

// queryValueCount returns how many values a single-counter query writes: the
// counter, followed by the availability or status value if requested.
func queryValueCount(flags QueryResultFlags) uint64 {
	if flags&(QueryResultWithAvailability|QueryResultWithStatusKHR) != 0 {
		return 2
	}
	return 1
}

// GetQueryPoolResults retrieves results from a query pool as a byte slice.
//
// stride is the byte distance between the results of consecutive queries.
// A stride of 0 derives the stride from flags (4 or 8 bytes, doubled when
// QueryResultWithAvailability or QueryResultWithStatusKHR is set), which is only correct for query types
// that write a single counter per query (occlusion, timestamp). Pipeline
// statistics queries write one counter per enabled statistic bit and must
// pass an explicit stride of numStatistics x 4 (or x 8 with QueryResult64Bit).
// Likewise, video encode feedback queries write one value per selected feedback
// bit, plus the status, and QueryTypeResultStatusOnlyKHR queries write only the
// status, so that their stride is 4 (or 8 with QueryResult64Bit).
//
// The returned Result is Success or NotReady with a nil error; without
// QueryResultWait, NotReady means some queries had no results available and
// the corresponding buffer entries were left unmodified. The error is
// non-nil only for real failures.
func GetQueryPoolResults(device Device, queryPool QueryPool, firstQuery, queryCount uint32, dataSize uint64, stride DeviceSize, flags QueryResultFlags) ([]byte, Result, error) {
	if device == nil {
		return nil, 0, NewValidationError("device", "cannot be nil")
	}
	if queryPool == nil {
		return nil, 0, NewValidationError("queryPool", "cannot be nil")
	}
	if queryCount == 0 {
		return nil, 0, NewValidationError("queryCount", "must be greater than 0")
	}
	if dataSize == 0 {
		return nil, 0, NewValidationError("dataSize", "must be greater than 0")
	}

	// One value is 4 or 8 bytes, plus another one for the interleaved
	// availability or status.
	elemSize := uint64(4)
	if flags&QueryResult64Bit != 0 {
		elemSize = 8
	}
	valueSize := elemSize
	elemSize *= queryValueCount(flags)
	if stride == 0 {
		stride = DeviceSize(elemSize)
	} else if uint64(stride) == valueSize && flags&(QueryResultWithAvailability|QueryResultWithStatusKHR) == QueryResultWithStatusKHR {
		// QueryTypeResultStatusOnlyKHR queries write the status without a
		// counter in front of it.
		elemSize = valueSize
	}
	// The spec only requires the last query's data to fit:
	// dataSize >= (queryCount-1)*stride + <one query's data size>.
	// Written as a division because the product can overflow.
	if elemSize > dataSize || (queryCount > 1 && uint64(stride) > (dataSize-elemSize)/uint64(queryCount-1)) {
		return nil, 0, NewValidationError("dataSize", "too small for the requested queries at this stride")
	}

	data := make([]byte, dataSize)
	result := Result(C.vkGetQueryPoolResults(
		C.VkDevice(device),
		C.VkQueryPool(queryPool),
		C.uint32_t(firstQuery),
		C.uint32_t(queryCount),
		C.size_t(dataSize),
		unsafe.Pointer(&data[0]),
		C.VkDeviceSize(stride),
		C.VkQueryResultFlags(flags),
	))

	// NotReady is not an error for non-wait queries
	if result != Success && result != NotReady {
		return nil, result, NewVulkanError(result, "GetQueryPoolResults", "failed to get query pool results")
	}

	return data, result, nil
}

// validateQueryPoolResultsParams validates common parameters for query pool results
func validateQueryPoolResultsParams(device Device, queryPool QueryPool, queryCount uint32) error {
	if device == nil {
		return NewValidationError("device", "cannot be nil")
	}
	if queryPool == nil {
		return NewValidationError("queryPool", "cannot be nil")
	}
	if queryCount == 0 {
		return NewValidationError("queryCount", "must be greater than 0")
	}
	return nil
}

// getQueryPoolResultsTyped is the shared implementation for the typed
// query-result helpers. The stride is one element (doubled when availability
// values are interleaved), so it is only correct for query types that write
// a single counter per query.
func getQueryPoolResultsTyped[T uint32 | uint64](device Device, queryPool QueryPool, firstQuery, queryCount uint32, flags QueryResultFlags, op string) ([]T, Result, error) {
	if err := validateQueryPoolResultsParams(device, queryPool, queryCount); err != nil {
		return nil, 0, err
	}
	elemSize := unsafe.Sizeof(T(0))
	valueCount := queryValueCount(flags)
	stride := C.VkDeviceSize(elemSize) * C.VkDeviceSize(valueCount)
	results := make([]T, uint64(queryCount)*valueCount)
	result := Result(C.vkGetQueryPoolResults(C.VkDevice(device), C.VkQueryPool(queryPool),
		C.uint32_t(firstQuery), C.uint32_t(queryCount), C.size_t(uintptr(len(results))*elemSize),
		unsafe.Pointer(&results[0]), stride, C.VkQueryResultFlags(flags)))
	if result != Success && result != NotReady {
		return nil, result, NewVulkanError(result, op, "failed to get query pool results")
	}
	return results, result, nil
}

// GetQueryPoolResultsUint32 retrieves 32-bit query results. It is a
// convenience for query types that write a single counter per query
// (occlusion, timestamp); use GetQueryPoolResults with an explicit stride
// for pipeline statistics queries.
//
// The returned Result is Success or NotReady with a nil error; without
// QueryResultWait, NotReady means some queries had no results available and
// the corresponding slice entries were left as zero.
func GetQueryPoolResultsUint32(device Device, queryPool QueryPool, firstQuery, queryCount uint32, flags QueryResultFlags) ([]uint32, Result, error) {
	flags = flags &^ QueryResult64Bit // Mask off 64-bit flag
	return getQueryPoolResultsTyped[uint32](device, queryPool, firstQuery, queryCount, flags, "GetQueryPoolResultsUint32")
}

// GetQueryPoolResultsUint64 retrieves 64-bit query results. It is a
// convenience for query types that write a single counter per query
// (occlusion, timestamp); use GetQueryPoolResults with an explicit stride
// for pipeline statistics queries.
//
// The returned Result is Success or NotReady with a nil error; without
// QueryResultWait, NotReady means some queries had no results available and
// the corresponding slice entries were left as zero.
func GetQueryPoolResultsUint64(device Device, queryPool QueryPool, firstQuery, queryCount uint32, flags QueryResultFlags) ([]uint64, Result, error) {
	flags = flags | QueryResult64Bit // Ensure 64-bit flag is set
	return getQueryPoolResultsTyped[uint64](device, queryPool, firstQuery, queryCount, flags, "GetQueryPoolResultsUint64")
}

// ============================================================================
// Query Commands
// ============================================================================

// CmdBeginQuery begins a query
func CmdBeginQuery(commandBuffer CommandBuffer, queryPool QueryPool, query uint32, flags QueryControlFlags) {
	if commandBuffer == nil || queryPool == nil {
		return
	}
	C.vkCmdBeginQuery(
		C.VkCommandBuffer(commandBuffer),
		C.VkQueryPool(queryPool),
		C.uint32_t(query),
		C.VkQueryControlFlags(flags),
	)
}

// CmdEndQuery ends a query
func CmdEndQuery(commandBuffer CommandBuffer, queryPool QueryPool, query uint32) {
	if commandBuffer == nil || queryPool == nil {
		return
	}
	C.vkCmdEndQuery(
		C.VkCommandBuffer(commandBuffer),
		C.VkQueryPool(queryPool),
		C.uint32_t(query),
	)
}

// CmdResetQueryPool resets a range of queries in a query pool on the GPU
func CmdResetQueryPool(commandBuffer CommandBuffer, queryPool QueryPool, firstQuery, queryCount uint32) {
	if commandBuffer == nil || queryPool == nil {
		return
	}
	C.vkCmdResetQueryPool(
		C.VkCommandBuffer(commandBuffer),
		C.VkQueryPool(queryPool),
		C.uint32_t(firstQuery),
		C.uint32_t(queryCount),
	)
}

// CmdWriteTimestamp writes a device timestamp into a query object
func CmdWriteTimestamp(commandBuffer CommandBuffer, pipelineStage PipelineStageFlags, queryPool QueryPool, query uint32) {
	if commandBuffer == nil || queryPool == nil {
		return
	}
	C.vkCmdWriteTimestamp(
		C.VkCommandBuffer(commandBuffer),
		C.VkPipelineStageFlagBits(pipelineStage),
		C.VkQueryPool(queryPool),
		C.uint32_t(query),
	)
}

// CmdCopyQueryPoolResults copies the results of queries in a query pool to a buffer object
func CmdCopyQueryPoolResults(commandBuffer CommandBuffer, queryPool QueryPool, firstQuery, queryCount uint32, dstBuffer Buffer, dstOffset DeviceSize, stride DeviceSize, flags QueryResultFlags) {
	if commandBuffer == nil || queryPool == nil || dstBuffer == nil {
		return
	}
	C.vkCmdCopyQueryPoolResults(
		C.VkCommandBuffer(commandBuffer),
		C.VkQueryPool(queryPool),
		C.uint32_t(firstQuery),
		C.uint32_t(queryCount),
		C.VkBuffer(dstBuffer),
		C.VkDeviceSize(dstOffset),
		C.VkDeviceSize(stride),
		C.VkQueryResultFlags(flags),
	)
}

// ============================================================================
// Host Query Reset (Vulkan 1.2+)
// ============================================================================

// ResetQueryPool resets a range of queries in a query pool on the host (Vulkan 1.2+)
// This requires the hostQueryReset feature to be enabled
func ResetQueryPool(device Device, queryPool QueryPool, firstQuery, queryCount uint32) {
	if device == nil || queryPool == nil {
		return
	}
	C.vkResetQueryPool(
		C.VkDevice(device),
		C.VkQueryPool(queryPool),
		C.uint32_t(firstQuery),
		C.uint32_t(queryCount),
	)
}
