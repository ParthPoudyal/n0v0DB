package data

import "sync"

const MAX_BUFFER_FRAMES uint16 = 1000


type FrameID uint16

type PageTable struct {
	pt map[PageID]FrameID
}

type Replacer interface {
	Victim() (frameID FrameID, isAvailable bool) //frame that is eligible for eviction , if none isAvailable == False
	Pin(frameID FrameID)                         // Process thread is utilizing the buffer frame , removes from eviction candidate
	Unpin(frameID FrameID)                       // Process thread has released the buffer frame , marks frame as a potential candidate
}

type BufferFrame struct {
	page     *PageReader
	pinCount uint32
	isDirty  bool
	mu       sync.Mutex
}

type Buffer [MAX_BUFFER_FRAMES]BufferFrame

type BufferPool struct {
	frames      Buffer
	pageTable   *PageTable
	replacer    Replacer
	diskManager *DiskManager
}
