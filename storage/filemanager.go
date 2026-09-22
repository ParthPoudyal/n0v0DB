package storage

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
	Sync() error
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
		_ = file.Close()
		return nil, err
	}
	initialPages := uint32(info.Size() / int64(FIXED_PAGE_SIZE))
	return &DiskManager{
		file:     file,
		numPages: initialPages,
	}, nil
}

func (dm *DiskManager) AllocatePage() (PageID, error) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	pageID := PageID(dm.numPages)
	
	//* to note the file is not of definite size, and the size of the file expands as number of pages increases
	//* if someone were to call FetchPage() and read the page from the last page, before it is even allocated, it would be a problem
	//* Truncate page consumes given offset size within the file to create a space for a new page to be placed. 
	offset := int64(pageID+1) * int64(FIXED_PAGE_SIZE)
	if err := dm.file.Truncate(offset); err != nil {
		return 0, fmt.Errorf("failed to extend file for new page: %w", err)
	}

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

	if uint32(pageID) >= dm.numPages {
		return fmt.Errorf("cannot write pageID %d: out of allocated bounds", pageID)
	}

	offset := int64(pageID) * int64(FIXED_PAGE_SIZE)
	_, err := dm.file.WriteAt(page[:], offset)
	return err
}

// Sync forces physical disk write-through for crash safety
func (dm *DiskManager) Sync() error {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	return dm.file.Sync()
}

func (dm *DiskManager) Close() error {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	
	if err := dm.file.Sync(); err != nil {
		_ = dm.file.Close()
		return err
	}
	return dm.file.Close()
}