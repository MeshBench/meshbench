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

// Wear is how worn one of a board's flash chips is. Flash is erased a sector at
// a time and each sector is good for so many erases, so it is the busiest one
// that decides how long the chip lasts.
type Wear struct {
	Key   string
	Label string
	// Busiest is the most erases any one sector has had, At is where that
	// sector starts, and Run is how many of them came since the board started.
	Busiest uint32
	At      int64
	Run     uint32
	// Total is every sector's erases together, and Worn how many sectors have
	// been erased at all.
	Total uint64
	Worn  int
	// Rated is how many erases the maker promises a sector.
	Rated uint32
}
