package data

import (
	"errors"
	"fmt"
	"sync"
)

const FIXED_FRAME_POOL_SIZE int = 1000

type BufferPoolInfra interface {
	FetchPage(pageID PageID) (*Page, error)
	UnpinPage(pageID PageID, isDirty bool) error
	FlushPage(pageID PageID) error
	DeletePage(pageID PageID) error
	NewPage() (*Page, PageID, error)
}

type FrameID uint32

type Frame struct {
	page     *Page
	pageId   PageID
	pinCount uint32
	isDirty  bool
}

type BufferPool struct {
	poolSize    int
	pageTable   map[PageID]FrameID
	frameArray  []*Frame
	freeList    []FrameID
	replacer    Replacer
	diskManager DiskManagerInfra

	mu sync.Mutex
}

func NewBufferPool(dm DiskManagerInfra) (*BufferPool, error) {
	replacer, err := NewLRUreplacer()
	if err != nil {
		return nil, err
	}

	bp := &BufferPool{
		poolSize:    FIXED_FRAME_POOL_SIZE,
		diskManager: dm,
		replacer:    replacer,
		frameArray:  make([]*Frame, FIXED_FRAME_POOL_SIZE),
		pageTable:   make(map[PageID]FrameID),
		freeList:    make([]FrameID, FIXED_FRAME_POOL_SIZE),
	}

	// Pre-allocate frames and populate free list
	for i := 0; i < FIXED_FRAME_POOL_SIZE; i++ {
		bp.frameArray[i] = &Frame{page: &Page{}}
		bp.freeList[i] = FrameID(i)
	}

	return bp, nil
}

func (bp *BufferPool) flushFrameLocked(frame *Frame) error {
	if !frame.isDirty {
		return nil
	}
	if err := bp.diskManager.WritePage(frame.pageId, frame.page); err != nil {
		return fmt.Errorf("failed to flush page %d: %w", frame.pageId, err)
	}
	frame.isDirty = false
	return nil
}

func (bp *BufferPool) FetchPage(pageID PageID) (*Page, error) {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	// 1. Check if page is already cached in memory
	if frameID, ok := bp.pageTable[pageID]; ok {
		frame := bp.frameArray[frameID]
		frame.pinCount++
		bp.replacer.Pin(frameID)
		return frame.page, nil
	}

	// 2. Find an available frame slot
	var frameID FrameID

	if len(bp.freeList) > 0 {
		// Pop frame from free list
		frameID = bp.freeList[len(bp.freeList)-1]
		bp.freeList = bp.freeList[:len(bp.freeList)-1]
	} else {
		// Buffer pool is full; acquire victim from replacer
		var ok bool
		frameID, ok = bp.replacer.Victim()
		if !ok {
			return nil, errors.New("all frames in buffer pool are pinned")
		}

		victimFrame := bp.frameArray[frameID]

		// Write dirty data to disk before overwriting
		if victimFrame.isDirty {
			if err := bp.diskManager.WritePage(victimFrame.pageId, victimFrame.page); err != nil {
				return nil, fmt.Errorf("failed to flush victim page %d: %w", victimFrame.pageId, err)
			}
			victimFrame.isDirty = false
		}

		// Remove old lookup mapping
		delete(bp.pageTable, victimFrame.pageId)
	}

	// 3. Read page data from disk into frame buffer
	frame := bp.frameArray[frameID]
	if err := bp.diskManager.FetchPage(pageID, frame.page); err != nil {
		// Restore free frame if disk fetch fails
		bp.freeList = append(bp.freeList, frameID)
		return nil, err
	}

	// 4. Update frame state and page table mapping
	frame.pageId = pageID
	frame.pinCount = 1
	frame.isDirty = false

	bp.pageTable[pageID] = frameID
	bp.replacer.Pin(frameID)

	return frame.page, nil
}

func (bp *BufferPool) UnpinPage(pageID PageID, isDirty bool) error {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	frameID, ok := bp.pageTable[pageID]
	if !ok {
		return errors.New("Page not found in the buffer pool")
	}

	frame := bp.frameArray[frameID]
	if frame.pinCount == 0 {
		return errors.New("the frame is not currently pinned")
	}
	if isDirty {
		frame.isDirty = true
	}
	frame.pinCount--
	if frame.pinCount == 0 {
		bp.replacer.Unpin(frameID)
	}
	return nil
}
func (bp *BufferPool) FlushPage(pageID PageID) error {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	frameID, ok := bp.pageTable[pageID]
	if !ok {
		return errors.New("page not found in buffer pool")
	}

	frame := bp.frameArray[frameID]
	if err := bp.diskManager.WritePage(frame.pageId, frame.page); err != nil {
		return err
	}
	frame.isDirty = false
	return nil
}

func (bp *BufferPool) NewPage() (*Page, PageID, error) {
	bp.mu.Lock()
	defer bp.mu.Unlock()

	// * Find a avalable frame slot
	// * Prefer a free frame, else replace

	var frameID FrameID

	if len(bp.freeList) > 0 {
		frameID = bp.freeList[len(bp.freeList)-1]
		bp.freeList = bp.freeList[:len(bp.freeList)-1]
	}else{
		
		frameID , ok := bp.replacer.Victim()
		if !ok { 
			return nil , 0 , errors.New("All frames in the buffer pool are pinned")
		}

		victimFrame := bp.frameArray[frameID]
		if victimFrame.isDirty{
			err := bp.flushFrameLocked(victimFrame)
			if err != nil { 
				return nil , 0 , err
			}
			delete(bp.pageTable, victimFrame.pageId)
		}
	}
	pageID , err := bp.diskManager.AllocatePage()
	if err != nil{ 
		bp.freeList = append(bp.freeList, frameID)
		return nil, 0 , err
	}

	frame := bp.frameArray[frameID]
	frame = &Frame{
		page : &Page{}, 
		pageId: pageID,
		pinCount: 1,
		isDirty: true ,
	}
	 bp.pageTable[pageID] = frameID
	bp.replacer.Pin(frameID)

	return frame.page, pageID, nil 
}
