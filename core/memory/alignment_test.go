package memory

import (
	"fmt"
	"testing"
	"unsafe"
)

// RecordUnaligned places bool and byte fields around an int64, introducing padding.
type RecordUnaligned struct {
	Active bool
	ID     int64
	Flag   byte
}

// RecordAligned orders fields from largest alignment to smallest to minimise padding.
type RecordAligned struct {
	ID     int64
	Active bool
	Flag   byte
}

func Example_structFieldAlignment() {
	var u RecordUnaligned
	var a RecordAligned

	fmt.Printf("RecordUnaligned: size=%d offsets=(Active:%d, ID:%d, Flag:%d)\n",
		unsafe.Sizeof(u),
		unsafe.Offsetof(u.Active),
		unsafe.Offsetof(u.ID),
		unsafe.Offsetof(u.Flag),
	)
	fmt.Printf("RecordAligned:   size=%d offsets=(ID:%d, Active:%d, Flag:%d)\n",
		unsafe.Sizeof(a),
		unsafe.Offsetof(a.ID),
		unsafe.Offsetof(a.Active),
		unsafe.Offsetof(a.Flag),
	)

	// Output:
	// RecordUnaligned: size=24 offsets=(Active:0, ID:8, Flag:16)
	// RecordAligned:   size=16 offsets=(ID:0, Active:8, Flag:9)
}

func TestStructFieldAlignment(t *testing.T) {
	unalignedSize := unsafe.Sizeof(RecordUnaligned{})
	alignedSize := unsafe.Sizeof(RecordAligned{})

	if alignedSize >= unalignedSize {
		t.Fatalf("expected aligned struct (%d bytes) to be smaller than unaligned (%d bytes)", alignedSize, unalignedSize)
	}

	if unsafe.Alignof(int64(0)) == 8 {
		if unalignedSize != 24 || alignedSize != 16 {
			t.Fatalf("unexpected 64-bit struct sizes: unaligned=%d aligned=%d", unalignedSize, alignedSize)
		}
	}

	const count = 10_000
	unalignedSliceBytes := uintptr(count) * unalignedSize
	alignedSliceBytes := uintptr(count) * alignedSize
	if alignedSliceBytes >= unalignedSliceBytes {
		t.Fatalf("expected slice footprint reduction, got aligned=%d unaligned=%d", alignedSliceBytes, unalignedSliceBytes)
	}
}
