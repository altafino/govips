package img

import "github.com/altafino/govips/v2/vips"

type memStats struct{ mem int64 }

func readMem(out *memStats) {
	var stats vips.MemoryStats
	vips.ReadVipsMemStats(&stats)
	out.mem = stats.Mem
}
