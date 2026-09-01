package data

import (
	"fmt"
	"os"
	"sync"
)

type PageID uint32

type DiskManagerInfra interface {
	FetchPage(pageID PageID, page *Page) error
	AllocatePage() (PageID, error)
	WritePage(pageID PageID, page *Page) error
	Close() error
}

type DiskManager struct {
	file     *os.File
	numPages uint32
	mu       sync.Mutex
}

func NewDiskManager(path string) (*DiskManager, error) {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	initialPages := uint32(info.Size() / int64(FIXED_PAGE_SIZE))
	dm := &DiskManager{
		file:     file,
		numPages: initialPages,
	}
	return dm, nil
}

func (dm *DiskManager) AllocatePage() (PageID, error) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	pageID := PageID(dm.numPages)
	dm.numPages++

	return pageID, nil
}

func (dm *DiskManager) FetchPage(pageID PageID, page *Page) error {
	if page == nil {
		return fmt.Errorf("provided page buffer cannot be nil")
	}

	dm.mu.Lock()
	defer dm.mu.Unlock()

	if uint32(pageID) >= dm.numPages {
		return fmt.Errorf("pageID %d is out of bounds", pageID)
	}
	offset := int64(pageID) * int64(FIXED_PAGE_SIZE)

	_, err := dm.file.ReadAt(page[:], offset)
	return err
}

func (dm *DiskManager) WritePage(pageID PageID, page *Page) error {
	if page == nil {
		return fmt.Errorf("provided page buffer cannot be nil")
	}

	dm.mu.Lock()
	defer dm.mu.Unlock()

	offset := int64(pageID) * int64(FIXED_PAGE_SIZE)

	_, err := dm.file.WriteAt(page[:], offset)
	if err != nil {
		return err
	}
	return nil
}

func (dm *DiskManager) Close() error {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	return dm.file.Close()
}