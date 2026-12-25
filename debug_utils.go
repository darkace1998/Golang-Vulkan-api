package vulkan

/*
#include <vulkan/vulkan.h>
#include <stdlib.h>

// Function pointers of VK_EXT_debug_utils, resolved for one instance.
typedef struct {
    PFN_vkCreateDebugUtilsMessengerEXT vkCreateDebugUtilsMessengerEXT;
    PFN_vkDestroyDebugUtilsMessengerEXT vkDestroyDebugUtilsMessengerEXT;
    PFN_vkSetDebugUtilsObjectNameEXT vkSetDebugUtilsObjectNameEXT;
    PFN_vkCmdBeginDebugUtilsLabelEXT vkCmdBeginDebugUtilsLabelEXT;
    PFN_vkCmdEndDebugUtilsLabelEXT vkCmdEndDebugUtilsLabelEXT;
    PFN_vkCmdInsertDebugUtilsLabelEXT vkCmdInsertDebugUtilsLabelEXT;
    PFN_vkQueueBeginDebugUtilsLabelEXT vkQueueBeginDebugUtilsLabelEXT;
    PFN_vkQueueEndDebugUtilsLabelEXT vkQueueEndDebugUtilsLabelEXT;
    PFN_vkQueueInsertDebugUtilsLabelEXT vkQueueInsertDebugUtilsLabelEXT;
} DebugUtilsTable;

static void loadDebugUtilsTable(VkInstance instance, DebugUtilsTable* table) {
    table->vkCreateDebugUtilsMessengerEXT = (PFN_vkCreateDebugUtilsMessengerEXT)vkGetInstanceProcAddr(instance, "vkCreateDebugUtilsMessengerEXT");
    table->vkDestroyDebugUtilsMessengerEXT = (PFN_vkDestroyDebugUtilsMessengerEXT)vkGetInstanceProcAddr(instance, "vkDestroyDebugUtilsMessengerEXT");
    table->vkSetDebugUtilsObjectNameEXT = (PFN_vkSetDebugUtilsObjectNameEXT)vkGetInstanceProcAddr(instance, "vkSetDebugUtilsObjectNameEXT");
    table->vkCmdBeginDebugUtilsLabelEXT = (PFN_vkCmdBeginDebugUtilsLabelEXT)vkGetInstanceProcAddr(instance, "vkCmdBeginDebugUtilsLabelEXT");
    table->vkCmdEndDebugUtilsLabelEXT = (PFN_vkCmdEndDebugUtilsLabelEXT)vkGetInstanceProcAddr(instance, "vkCmdEndDebugUtilsLabelEXT");
    table->vkCmdInsertDebugUtilsLabelEXT = (PFN_vkCmdInsertDebugUtilsLabelEXT)vkGetInstanceProcAddr(instance, "vkCmdInsertDebugUtilsLabelEXT");
    table->vkQueueBeginDebugUtilsLabelEXT = (PFN_vkQueueBeginDebugUtilsLabelEXT)vkGetInstanceProcAddr(instance, "vkQueueBeginDebugUtilsLabelEXT");
    table->vkQueueEndDebugUtilsLabelEXT = (PFN_vkQueueEndDebugUtilsLabelEXT)vkGetInstanceProcAddr(instance, "vkQueueEndDebugUtilsLabelEXT");
    table->vkQueueInsertDebugUtilsLabelEXT = (PFN_vkQueueInsertDebugUtilsLabelEXT)vkGetInstanceProcAddr(instance, "vkQueueInsertDebugUtilsLabelEXT");
}

// Forward declaration of the callback exported by Go.
extern VkBool32 debugUtilsCallbackEXT(
    VkDebugUtilsMessageSeverityFlagBitsEXT messageSeverity,
    VkDebugUtilsMessageTypeFlagsEXT messageTypes,
    VkDebugUtilsMessengerCallbackDataEXT* pCallbackData,
    void* pUserData);

// Helper function to return the C function pointer to Go
static PFN_vkDebugUtilsMessengerCallbackEXT getDebugCallbackFunc() {
    return (PFN_vkDebugUtilsMessengerCallbackEXT)debugUtilsCallbackEXT;
}

static VkResult call_vkCreateDebugUtilsMessengerEXT(const DebugUtilsTable* table, VkInstance instance, const VkDebugUtilsMessengerCreateInfoEXT* pCreateInfo, const VkAllocationCallbacks* pAllocator, VkDebugUtilsMessengerEXT* pMessenger) {
    if (table->vkCreateDebugUtilsMessengerEXT == NULL) return VK_ERROR_EXTENSION_NOT_PRESENT;
    return table->vkCreateDebugUtilsMessengerEXT(instance, pCreateInfo, pAllocator, pMessenger);
}

static void call_vkDestroyDebugUtilsMessengerEXT(const DebugUtilsTable* table, VkInstance instance, VkDebugUtilsMessengerEXT messenger, const VkAllocationCallbacks* pAllocator) {
    if (table->vkDestroyDebugUtilsMessengerEXT != NULL) {
        table->vkDestroyDebugUtilsMessengerEXT(instance, messenger, pAllocator);
    }
}

static VkResult call_vkSetDebugUtilsObjectNameEXT(const DebugUtilsTable* table, VkDevice device, const VkDebugUtilsObjectNameInfoEXT* pNameInfo) {
    if (table->vkSetDebugUtilsObjectNameEXT == NULL) return VK_ERROR_EXTENSION_NOT_PRESENT;
    return table->vkSetDebugUtilsObjectNameEXT(device, pNameInfo);
}

static void call_vkCmdBeginDebugUtilsLabelEXT(const DebugUtilsTable* table, VkCommandBuffer commandBuffer, const VkDebugUtilsLabelEXT* pLabelInfo) {
    if (table->vkCmdBeginDebugUtilsLabelEXT != NULL) {
        table->vkCmdBeginDebugUtilsLabelEXT(commandBuffer, pLabelInfo);
    }
}

static void call_vkCmdEndDebugUtilsLabelEXT(const DebugUtilsTable* table, VkCommandBuffer commandBuffer) {
    if (table->vkCmdEndDebugUtilsLabelEXT != NULL) {
        table->vkCmdEndDebugUtilsLabelEXT(commandBuffer);
    }
}

static void call_vkCmdInsertDebugUtilsLabelEXT(const DebugUtilsTable* table, VkCommandBuffer commandBuffer, const VkDebugUtilsLabelEXT* pLabelInfo) {
    if (table->vkCmdInsertDebugUtilsLabelEXT != NULL) {
        table->vkCmdInsertDebugUtilsLabelEXT(commandBuffer, pLabelInfo);
    }
}

static void call_vkQueueBeginDebugUtilsLabelEXT(const DebugUtilsTable* table, VkQueue queue, const VkDebugUtilsLabelEXT* pLabelInfo) {
    if (table->vkQueueBeginDebugUtilsLabelEXT != NULL) {
        table->vkQueueBeginDebugUtilsLabelEXT(queue, pLabelInfo);
    }
}

static void call_vkQueueEndDebugUtilsLabelEXT(const DebugUtilsTable* table, VkQueue queue) {
    if (table->vkQueueEndDebugUtilsLabelEXT != NULL) {
        table->vkQueueEndDebugUtilsLabelEXT(queue);
    }
}

static void call_vkQueueInsertDebugUtilsLabelEXT(const DebugUtilsTable* table, VkQueue queue, const VkDebugUtilsLabelEXT* pLabelInfo) {
    if (table->vkQueueInsertDebugUtilsLabelEXT != NULL) {
        table->vkQueueInsertDebugUtilsLabelEXT(queue, pLabelInfo);
    }
}
*/
import "C"
import (
	"runtime/cgo"
	"sync"
	"unsafe"
)

// debugUtilsFunctions holds the debug utils functions of one instance.
type debugUtilsFunctions struct {
	instance Instance
	table    C.DebugUtilsTable
}

var (
	debugUtilsFuncsMu     sync.RWMutex
	debugUtilsFuncsByInst = make(map[Instance]*debugUtilsFunctions)
	// debugUtilsFuncsDefault is the first loaded instance. It serves the
	// functions that take a device, queue or command buffer and therefore do
	// not know their instance.
	debugUtilsFuncsDefault *debugUtilsFunctions
)

// LoadDebugUtilsFunctions loads the debug utils functions for an instance that
// was created with VK_EXT_debug_utils. CreateDebugUtilsMessengerEXT does this
// automatically; call it explicitly to use object names or labels without a
// messenger. The functions are unloaded when the instance is destroyed.
func LoadDebugUtilsFunctions(instance Instance) {
	if instance != nil {
		debugUtilsFunctionsForInstance(instance)
	}
}

// debugUtilsFunctionsForInstance returns the functions of an instance, loading
// them on first use.
func debugUtilsFunctionsForInstance(instance Instance) *debugUtilsFunctions {
	debugUtilsFuncsMu.Lock()
	defer debugUtilsFuncsMu.Unlock()

	if funcs := debugUtilsFuncsByInst[instance]; funcs != nil {
		return funcs
	}

	funcs := &debugUtilsFunctions{instance: instance}
	C.loadDebugUtilsTable(C.VkInstance(instance), &funcs.table)
	debugUtilsFuncsByInst[instance] = funcs
	if debugUtilsFuncsDefault == nil {
		debugUtilsFuncsDefault = funcs
	}
	return funcs
}

// defaultDebugUtilsFunctions returns the functions of the first loaded
// instance, or an empty table when none is loaded.
func defaultDebugUtilsFunctions() *debugUtilsFunctions {
	debugUtilsFuncsMu.RLock()
	defer debugUtilsFuncsMu.RUnlock()
	if debugUtilsFuncsDefault == nil {
		return &debugUtilsFunctions{}
	}
	return debugUtilsFuncsDefault
}

// unloadDebugUtilsFunctions drops the functions of a destroyed instance.
func unloadDebugUtilsFunctions(instance Instance) {
	debugUtilsFuncsMu.Lock()
	defer debugUtilsFuncsMu.Unlock()
	delete(debugUtilsFuncsByInst, instance)
	if debugUtilsFuncsDefault != nil && debugUtilsFuncsDefault.instance == instance {
		debugUtilsFuncsDefault = nil
		for _, funcs := range debugUtilsFuncsByInst {
			debugUtilsFuncsDefault = funcs
			break
		}
	}
}

// DebugCallbackFunc is the Go callback type for debug messages
type DebugCallbackFunc func(
	messageSeverity DebugUtilsMessageSeverityFlags,
	messageType DebugUtilsMessageTypeFlags,
	callbackData *DebugUtilsMessengerCallbackData,
) bool

//export debugUtilsCallbackEXT
func debugUtilsCallbackEXT(
	messageSeverity C.VkDebugUtilsMessageSeverityFlagBitsEXT,
	messageTypes C.VkDebugUtilsMessageTypeFlagsEXT,
	pCallbackData *C.VkDebugUtilsMessengerCallbackDataEXT,
	pUserData unsafe.Pointer,
) C.VkBool32 {
	if pUserData == nil {
		return C.VK_FALSE
	}

	// Restore the Go callback from the handle
	if pCallbackData == nil {
		return C.VK_FALSE
	}
	handle := *(*cgo.Handle)(pUserData)
	val := handle.Value()
	callback, ok := val.(DebugCallbackFunc)
	if !ok {
		return C.VK_FALSE
	}

	data := &DebugUtilsMessengerCallbackData{
		MessageIDName:   C.GoString(pCallbackData.pMessageIdName),
		MessageIDNumber: int32(pCallbackData.messageIdNumber),
		Message:         C.GoString(pCallbackData.pMessage),
	}

	if callback(
		DebugUtilsMessageSeverityFlags(messageSeverity),
		DebugUtilsMessageTypeFlags(messageTypes),
		data,
	) {
		return C.VK_TRUE
	}
	return C.VK_FALSE
}

// CreateDebugUtilsMessengerEXT creates a debug messenger
func CreateDebugUtilsMessengerEXT(instance Instance, createInfo *DebugUtilsMessengerCreateInfo, callback DebugCallbackFunc) (DebugUtilsMessengerEXT, error) {
	if instance == nil {
		return nil, NewValidationError("instance", "cannot be nil")
	}
	if createInfo == nil {
		return nil, NewValidationError("createInfo", "cannot be nil")
	}
	if callback == nil {
		return nil, NewValidationError("callback", "cannot be nil")
	}

	// Create a cgo handle to store the Go callback safely
	handle := cgo.NewHandle(callback)
	// Allocate C memory to hold the handle so we can pass it as pUserData
	pUserData := C.malloc(C.size_t(unsafe.Sizeof(handle)))
	*(*cgo.Handle)(pUserData) = handle

	var cCreateInfo C.VkDebugUtilsMessengerCreateInfoEXT
	cCreateInfo.sType = C.VK_STRUCTURE_TYPE_DEBUG_UTILS_MESSENGER_CREATE_INFO_EXT
	cCreateInfo.pNext = nil
	cCreateInfo.flags = 0
	cCreateInfo.messageSeverity = C.VkDebugUtilsMessageSeverityFlagsEXT(createInfo.MessageSeverity)
	cCreateInfo.messageType = C.VkDebugUtilsMessageTypeFlagsEXT(createInfo.MessageType)

	// Get the C function pointer via our helper function
	cCreateInfo.pfnUserCallback = C.getDebugCallbackFunc()
	cCreateInfo.pUserData = pUserData

	var messenger C.VkDebugUtilsMessengerEXT
	funcs := debugUtilsFunctionsForInstance(instance)
	res := C.call_vkCreateDebugUtilsMessengerEXT(&funcs.table, C.VkInstance(instance), &cCreateInfo, nil, &messenger)
	if Result(res) != Success {
		// Clean up the handle if creation fails
		handle.Delete()
		C.free(pUserData)
		return nil, NewVulkanError(Result(res), "vkCreateDebugUtilsMessengerEXT", "failed to create debug messenger")
	}

	messengerUserDataMu.Lock()
	messengerUserData[DebugUtilsMessengerEXT(messenger)] = messengerCallbackData{handle: handle, pUserData: pUserData}
	messengerUserDataMu.Unlock()

	trackResource("DebugUtilsMessenger", unsafe.Pointer(messenger))
	return DebugUtilsMessengerEXT(messenger), nil
}

// messengerCallbackData tracks the cgo.Handle and C allocation backing a
// messenger's pUserData so both can be released on destroy.
type messengerCallbackData struct {
	handle    cgo.Handle
	pUserData unsafe.Pointer
}

var (
	messengerUserDataMu sync.Mutex
	messengerUserData   = make(map[DebugUtilsMessengerEXT]messengerCallbackData)
)

// DestroyDebugUtilsMessengerEXT destroys a debug messenger
func DestroyDebugUtilsMessengerEXT(instance Instance, messenger DebugUtilsMessengerEXT) {
	if instance == nil || messenger == nil {
		return
	}

	// Take the entry out before destroying: afterwards another goroutine may
	// be handed the same handle value for a new messenger.
	messengerUserDataMu.Lock()
	data, ok := messengerUserData[messenger]
	delete(messengerUserData, messenger)
	messengerUserDataMu.Unlock()

	untrackResource("DebugUtilsMessenger", unsafe.Pointer(messenger))
	funcs := debugUtilsFunctionsForInstance(instance)
	C.call_vkDestroyDebugUtilsMessengerEXT(&funcs.table, C.VkInstance(instance), C.VkDebugUtilsMessengerEXT(messenger), nil)

	// Release the cgo.Handle and the C memory that held it. The driver may use
	// them until the messenger is destroyed.
	if ok {
		data.handle.Delete()
		C.free(data.pUserData)
	}
}

// DebugUtilsObjectNameInfo defines parameters for naming an object
type DebugUtilsObjectNameInfo struct {
	ObjectType   ObjectType
	ObjectHandle uint64
	ObjectName   string
}

// DebugUtilsLabel specifies parameters for a debug label
type DebugUtilsLabel struct {
	LabelName string
	Color     [4]float32
}

// SetDebugUtilsObjectNameEXT gives a user-friendly name to an object
func SetDebugUtilsObjectNameEXT(device Device, nameInfo *DebugUtilsObjectNameInfo) error {
	if device == nil {
		return NewValidationError("device", "cannot be nil")
	}
	if nameInfo == nil {
		return NewValidationError("nameInfo", "cannot be nil")
	}

	cName := C.CString(nameInfo.ObjectName)
	defer C.free(unsafe.Pointer(cName))

	var cInfo C.VkDebugUtilsObjectNameInfoEXT
	cInfo.sType = C.VK_STRUCTURE_TYPE_DEBUG_UTILS_OBJECT_NAME_INFO_EXT
	cInfo.pNext = nil
	cInfo.objectType = C.VkObjectType(nameInfo.ObjectType)
	cInfo.objectHandle = C.uint64_t(nameInfo.ObjectHandle)
	cInfo.pObjectName = cName

	funcs := defaultDebugUtilsFunctions()
	res := C.call_vkSetDebugUtilsObjectNameEXT(&funcs.table, C.VkDevice(device), &cInfo)
	if Result(res) != Success {
		return NewVulkanError(Result(res), "vkSetDebugUtilsObjectNameEXT", "failed to set debug utils object name")
	}
	return nil
}

// CmdBeginDebugUtilsLabelEXT opens a command buffer debug label region
func CmdBeginDebugUtilsLabelEXT(commandBuffer CommandBuffer, labelInfo *DebugUtilsLabel) {
	if commandBuffer == nil || labelInfo == nil {
		return
	}

	cLabelName := C.CString(labelInfo.LabelName)
	defer C.free(unsafe.Pointer(cLabelName))

	var cInfo C.VkDebugUtilsLabelEXT
	cInfo.sType = C.VK_STRUCTURE_TYPE_DEBUG_UTILS_LABEL_EXT
	cInfo.pNext = nil
	cInfo.pLabelName = cLabelName
	cInfo.color[0] = C.float(labelInfo.Color[0])
	cInfo.color[1] = C.float(labelInfo.Color[1])
	cInfo.color[2] = C.float(labelInfo.Color[2])
	cInfo.color[3] = C.float(labelInfo.Color[3])

	funcs := defaultDebugUtilsFunctions()
	C.call_vkCmdBeginDebugUtilsLabelEXT(&funcs.table, C.VkCommandBuffer(commandBuffer), &cInfo)
}

// CmdEndDebugUtilsLabelEXT closes a command buffer debug label region
func CmdEndDebugUtilsLabelEXT(commandBuffer CommandBuffer) {
	if commandBuffer == nil {
		return
	}
	funcs := defaultDebugUtilsFunctions()
	C.call_vkCmdEndDebugUtilsLabelEXT(&funcs.table, C.VkCommandBuffer(commandBuffer))
}

// CmdInsertDebugUtilsLabelEXT inserts a single debug label into a command buffer
func CmdInsertDebugUtilsLabelEXT(commandBuffer CommandBuffer, labelInfo *DebugUtilsLabel) {
	if commandBuffer == nil || labelInfo == nil {
		return
	}

	cLabelName := C.CString(labelInfo.LabelName)
	defer C.free(unsafe.Pointer(cLabelName))

	var cInfo C.VkDebugUtilsLabelEXT
	cInfo.sType = C.VK_STRUCTURE_TYPE_DEBUG_UTILS_LABEL_EXT
	cInfo.pNext = nil
	cInfo.pLabelName = cLabelName
	cInfo.color[0] = C.float(labelInfo.Color[0])
	cInfo.color[1] = C.float(labelInfo.Color[1])
	cInfo.color[2] = C.float(labelInfo.Color[2])
	cInfo.color[3] = C.float(labelInfo.Color[3])

	funcs := defaultDebugUtilsFunctions()
	C.call_vkCmdInsertDebugUtilsLabelEXT(&funcs.table, C.VkCommandBuffer(commandBuffer), &cInfo)
}

// QueueBeginDebugUtilsLabelEXT opens a queue debug label region
func QueueBeginDebugUtilsLabelEXT(queue Queue, labelInfo *DebugUtilsLabel) {
	if queue == nil || labelInfo == nil {
		return
	}

	cLabelName := C.CString(labelInfo.LabelName)
	defer C.free(unsafe.Pointer(cLabelName))

	var cInfo C.VkDebugUtilsLabelEXT
	cInfo.sType = C.VK_STRUCTURE_TYPE_DEBUG_UTILS_LABEL_EXT
	cInfo.pNext = nil
	cInfo.pLabelName = cLabelName
	cInfo.color[0] = C.float(labelInfo.Color[0])
	cInfo.color[1] = C.float(labelInfo.Color[1])
	cInfo.color[2] = C.float(labelInfo.Color[2])
	cInfo.color[3] = C.float(labelInfo.Color[3])

	funcs := defaultDebugUtilsFunctions()
	C.call_vkQueueBeginDebugUtilsLabelEXT(&funcs.table, C.VkQueue(queue), &cInfo)
}

// QueueEndDebugUtilsLabelEXT closes a queue debug label region
func QueueEndDebugUtilsLabelEXT(queue Queue) {
	if queue == nil {
		return
	}
	funcs := defaultDebugUtilsFunctions()
	C.call_vkQueueEndDebugUtilsLabelEXT(&funcs.table, C.VkQueue(queue))
}

// QueueInsertDebugUtilsLabelEXT inserts a single debug label into a queue
func QueueInsertDebugUtilsLabelEXT(queue Queue, labelInfo *DebugUtilsLabel) {
	if queue == nil || labelInfo == nil {
		return
	}

	cLabelName := C.CString(labelInfo.LabelName)
	defer C.free(unsafe.Pointer(cLabelName))

	var cInfo C.VkDebugUtilsLabelEXT
	cInfo.sType = C.VK_STRUCTURE_TYPE_DEBUG_UTILS_LABEL_EXT
	cInfo.pNext = nil
	cInfo.pLabelName = cLabelName
	cInfo.color[0] = C.float(labelInfo.Color[0])
	cInfo.color[1] = C.float(labelInfo.Color[1])
	cInfo.color[2] = C.float(labelInfo.Color[2])
	cInfo.color[3] = C.float(labelInfo.Color[3])

	funcs := defaultDebugUtilsFunctions()
	C.call_vkQueueInsertDebugUtilsLabelEXT(&funcs.table, C.VkQueue(queue), &cInfo)
}
