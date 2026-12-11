package stores

const (
	SMA MetricType = iota
	ROC
	ATR
	VMA
	PTH
)

type MetricType int

var metricTypeNames = map[MetricType]string{ //nolint:gochecknoglobals // static display-name lookup
	SMA: "SMA",
	ROC: "ROC",
	ATR: "ATR",
	VMA: "VMA",
	PTH: "PTH",
}

func (m MetricType) String() string {
	return metricTypeNames[m]
}
