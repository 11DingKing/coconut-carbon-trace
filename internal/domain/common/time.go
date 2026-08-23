package common

import "time"

// PlantTZ is the canonical business timezone used for production cutoffs and audit timestamps.
var PlantTZ = time.FixedZone("Asia/Shanghai", 8*60*60)

func Now() time.Time                        { return time.Now().In(PlantTZ) }
func Parse(value string) (time.Time, error) { return time.Parse(time.RFC3339, value) }
