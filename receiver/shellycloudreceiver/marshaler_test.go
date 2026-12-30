package shellycloudreceiver

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.uber.org/zap"
)

func TestMarshalSwitchEnergy(t *testing.T) {
	for _, tc := range []struct {
		name   string
		gen    int
		status DeviceStatus
	}{
		{
			name:   "Gen1 converts watt-minutes",
			gen:    1,
			status: DeviceStatus{Meters: []Gen1Meter{{Total: 90}}},
		},
		{
			name: "Gen2 preserves watt-hours",
			gen:  2,
			status: DeviceStatus{Switches: map[string]SwitchStatus{
				"0": {AEnergy: AEnergy{Total: 1.5}},
			}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			md, err := newMarshaler(zap.NewNop()).MarshalMetrics([]deviceData{{
				info:   DeviceInfo{Gen: tc.gen},
				status: &tc.status,
			}})
			require.NoError(t, err)
			metrics := md.ResourceMetrics().At(0).ScopeMetrics().At(0).Metrics()
			for i := 0; i < metrics.Len(); i++ {
				metric := metrics.At(i)
				if metric.Name() != "shelly.switch.energy" {
					continue
				}
				require.Equal(t, "Wh", metric.Unit())
				require.Equal(t, pmetric.MetricTypeSum, metric.Type())
				require.Equal(t, pmetric.AggregationTemporalityCumulative, metric.Sum().AggregationTemporality())
				require.True(t, metric.Sum().IsMonotonic())
				points := metric.Sum().DataPoints()
				require.Equal(t, 1, points.Len())
				require.Equal(t, 1.5, points.At(0).DoubleValue())
				return
			}
			t.Fatal("missing shelly.switch.energy")
		})
	}
}
