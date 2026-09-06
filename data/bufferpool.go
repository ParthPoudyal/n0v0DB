package data

import (
	"container/list"
	"sync"
)

const FIXED_FRAME_POOL_SIZE int = 1000

type BufferPoolInfra interface {
	// check pagetable for the frame, if page found , increment pinCount for the frame
	FetchPage(pageID PageID) (*Page, error)

	// to uncheck or decrement a pinCount from a particular frame
	UnpinPage(pageID PageID, isDirty bool) error

	// Calls the diskmanager's WritePage --> persist in the disk
	FlushPage(pageID PageID) error

	// to get a frame PageID
	NewPage() (*Page, PageID)
}

// this interface is used to managee eviction strategy for the buffer pool
type Replacer interface {
	// used to select and return frameID eligible for eviction 
	Victim() (FrameID , bool) 

	// Pin tells the replacer that the frame is now in use and Cannot be evicted
	// removes frameID from candidate pool
	Pin(frameID FrameID) 

	// Unpin tells teh replacer that a frame's pincount reached 0 and can be evicted 
	// used to add a frame to the candidate pool 
	Unpin(frameID FrameID)
}






type LRUreplacer struct{
	// dictates the list of frames that can be replaced 
	mu sync.Mutex 
	capacity int 

	// a doubly linked list (tree), with teh Least recently used Frame as the head of hte tree.
	// Least recently used frame can directly be removed from teh head usign this datastructure. 
	lruList *list.List   

	nodeMap map[FrameID]*list.Element
} 

func NewLRUreplacer()(*LRUreplacer , error){ 

	lr := &LRUreplacer{
		capacity: FIXED_FRAME_POOL_SIZE,
		lruList: list.New().Init(),
		nodeMap: make(map[FrameID]*list.Element),
	}
	return lr, nil 
} 

func (lr *LRUreplacer)Pin(frameID FrameID){
	lr.mu.Lock()
	defer lr.mu.Unlock()

	element , ok := lr.nodeMap[frameID] 
	if ok {
		lr.lruList.Remove(element) 
	}
	delete(lr.nodeMap, frameID)
}

func (lr *LRUreplacer) Unpin(frameID FrameID) {
	lr.mu.Lock()
	defer lr.mu.Unlock()

	
	if _, exists := lr.nodeMap[frameID]; exists {
		return
	}


	elem := lr.lruList.PushBack(frameID)

	lr.nodeMap[frameID] = elem
}

func (lr *LRUreplacer)Victim()(FrameID , bool){
	lr.mu.Lock()
	defer lr.mu.Unlock()

	if lr.lruList.Len() == 0 {
		return 0 , false
	} 

	headElement := lr.lruList.Front() 
	victimframeID := headElement.Value.(FrameID) 

	lr.lruList.Remove(headElement) 

	delete (lr.nodeMap, victimframeID) 

	return victimframeID, true
}
type FrameID uint32

type Frame struct {
	page     *Page
	pageId   PageID
	pinCount uint32 // used to mark how many processes are using the page in the frame
	isDirty  bool
}
type BufferPool struct {
	// to check for presence in the frame array
	poolSize int
	pageTable map[PageID]FrameID
	// to store the frames
	frameArray     []*Frame
	// policy to replace the frames in the buffer pool manager
	replacer Replacer
	// using the disk manager interface
	diskManager DiskManagerInfra

	mu sync.Mutex
}


func NewBufferPool(dm DiskManagerInfra) (*BufferPool , error){
	bp := &BufferPool{
		poolSize: FIXED_FRAME_POOL_SIZE,
		diskManager : dm, 
		frameArray: make([]*Frame,FIXED_FRAME_POOL_SIZE),
		pageTable: make(map[PageID]FrameID),
	} 
	return bp , nil  
}