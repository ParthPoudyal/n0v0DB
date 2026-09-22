package storage

import (
	"container/list"
	"sync"
)

type Replacer interface {
	// find the head node to be evicted in the eviction list (frame to be evicted)
	Victim() (FrameID, bool)

	// this means that the frame shall not belong to the lru list (is non evictable)
	Pin(frameID FrameID)  

	// add the frame to the evictable (lru list) 
	Unpin(frameID FrameID)
}

type LRUreplacer struct {
	mu       sync.Mutex
	capacity int
	lruList  *list.List
	nodeMap  map[FrameID]*list.Element
}

func NewLRUreplacer() (*LRUreplacer, error) {
	return &LRUreplacer{
		capacity: FIXED_FRAME_POOL_SIZE,
		lruList:  list.New().Init(),
		nodeMap:  make(map[FrameID]*list.Element),
	}, nil
}

func (lr *LRUreplacer) Pin(frameID FrameID) {
	lr.mu.Lock()
	defer lr.mu.Unlock()

	if element, ok := lr.nodeMap[frameID]; ok {
		lr.lruList.Remove(element)
		delete(lr.nodeMap, frameID)
	}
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

func (lr *LRUreplacer) Victim() (FrameID, bool) {
	lr.mu.Lock()
	defer lr.mu.Unlock()

	if lr.lruList.Len() == 0 {
		return 0, false
	}

	headElement := lr.lruList.Front()
	victimframeID := headElement.Value.(FrameID)

	lr.lruList.Remove(headElement)
	delete(lr.nodeMap, victimframeID)

	return victimframeID, true
}
