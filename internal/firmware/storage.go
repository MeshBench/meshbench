package firmware

// Store is one of a board's persistent stores - a filesystem partition in its
// flash, its external flash chip, its card - and how much of it holds data.
//
// Used is read from what the store holds, not from the firmware, and Note
// says how it was counted: by the filesystem's own page table where its
// layout is known, otherwise by the blocks that are neither erased nor blank,
// which is closer to a high-water mark than to the sum of the files.
type Store struct {
	Key   string
	Label string
	Note  string
	Used  int64
	Size  int64
}
