package storage

import (
	"bytes"
	"encoding/binary"
	"errors"
)

const FIXED_PAGE_SIZE int = 4096 // 4KB
const PAGE_HEADER_SIZE uint16 = 12

type Page [FIXED_PAGE_SIZE]byte // * this represents the actual fixed size page for DB

// * Page header size : 12 bytes 
type PageHeader struct {
	PageID          uint32 // 4 bytes - unique identifier of this page within the file
	FreeSpaceOffset uint16 //2 byte
	SlotCount       uint16 // 2 bytes
	Flags           uint32 //4 bytes
}

// * Total on-disk size of PageHeader, kept as a constant so offset math
// * doesn't rely on magic numbers scattered across the file.

type PageWriter struct {
	page   *Page
	header *PageHeader
}

func NewPageWriter(page *Page, pageID uint32) (*PageWriter, error) {
	pw := &PageWriter{
		page: page,
		header: &PageHeader{
			PageID:          pageID,
			FreeSpaceOffset: uint16(FIXED_PAGE_SIZE), // * this is done due to converging nature of the page
			SlotCount:       0,
			Flags:           9,
		},
	}
	pw.SetHeader()
	return pw, nil
}
func (pw *PageWriter) SetHeader() {
	buf := bytes.NewBuffer(pw.page[0:0])
	_ = binary.Write(buf, binary.BigEndian, pw.header)

}

func (pw *PageWriter) SetRecord(record []byte) (slotID uint16, err error) {

	recordLen := uint16(len(record))

	// Header 12 bytes | Slots (n * 4 bytes) | NewSlot (4 byte) | ---------| FreeSpaceOffset (occupied records) |
	neededSpace := pw.header.FreeSpaceOffset - (PAGE_HEADER_SIZE + (uint16(pw.header.SlotCount) * 4) + uint16(4))

	if recordLen > neededSpace {
		return 0, errors.New("Record Lenght is greater than available page space")
	}
	// creating a new Slot to be placed in the page

	// copying the record into the page
	pw.header.FreeSpaceOffset -= recordLen
	copy(pw.page[pw.header.FreeSpaceOffset:], record)

	newSlot := &Slot{
		RecordOffset: pw.header.FreeSpaceOffset,
		RecordLen:    recordLen,
	}

	slotOffset := PAGE_HEADER_SIZE + (uint16(pw.header.SlotCount) * 4)
	buf := bytes.NewBuffer(pw.page[slotOffset:slotOffset])
	_ = binary.Write(buf, binary.BigEndian, newSlot.RecordOffset)
	_ = binary.Write(buf, binary.BigEndian, newSlot.RecordLen)

	slotID = pw.header.SlotCount
	pw.header.SlotCount++
	pw.SetHeader() // this is to add in the modifications in header

	return slotID, nil
}

type PageReader struct {
	page   *Page
	header *PageHeader
}

func NewPageReader(page *Page) (*PageReader, error) {
	pr := &PageReader{
		page:   page,
		header: &PageHeader{},
	}
	// this is to read the page header
	buf := bytes.NewReader(page[0:PAGE_HEADER_SIZE]) // the first 12 bytes are to taken and read as the header
	// from the selected buffer , which consists of 12 bytes, sequentially place the bytes from the buffer to teh pr.header fields
	_ = binary.Read(buf, binary.BigEndian, pr.header)

	return pr, nil
}

// GetPageID exposes the page's own ID once the header has been read.
// Useful for callers that only have a *Page (or its offset within the
// file) and need to confirm/identify which logical page they loaded.
func (pr *PageReader) GetPageID() uint32 {
	return pr.header.PageID
}

// * Single Slot takes 4 bytes of memory in a page
type Slot struct {
	RecordOffset uint16 // 2 bytes
	RecordLen    uint16 // 2 bytes
}

func (pr *PageReader) GetRecord(slotID uint16) (b []byte, err error) {

	slot := &Slot{}
	if slotID >= pr.header.SlotCount {
		return nil, errors.New("The slot ID lies beyond counts")
	}
	slotOffset := PAGE_HEADER_SIZE + uint16(slotID*4) // * 12 bytes header + 4 x SlotID (slot metadata is of 4 bytes each)

	buf := bytes.NewReader(pr.page[slotOffset : slotOffset+4])
	_ = binary.Read(buf, binary.BigEndian, slot)

	// extracting the payload
	recordData := make([]byte, slot.RecordLen)
	copy(recordData, pr.page[slot.RecordOffset:slot.RecordOffset+slot.RecordLen])

	return recordData, nil
}