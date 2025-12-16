package queryloader

var cachedData []QueryEntry

func SaveCache(entries []QueryEntry) {
	cachedData = entries
}

func LoadCache() []QueryEntry {
	return cachedData
}