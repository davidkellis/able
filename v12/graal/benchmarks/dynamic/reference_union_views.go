package main

type unionMetricCarrier struct {
	right bool
	value int64
}

func (value unionMetricCarrier) read() int64 {
	if value.right {
		return value.value * 2
	}
	return value.value
}

func (value unionMetricCarrier) flip() unionMetricCarrier {
	return unionMetricCarrier{right: !value.right, value: value.value + 3}
}

// The selected union implementation is known, so let native Go inline its
// concrete receiver rather than imposing an interface transport cost.
func measureUnionMetric(value unionMetricCarrier) int64 {
	return value.read() + value.flip().read()
}

func unionInterfaces(n int64) int64 {
	return measureUnionMetric(unionMetricCarrier{right: n%2 != 0, value: n})
}
