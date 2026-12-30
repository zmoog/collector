# Collector

Custom stripped-down build of the OpenTelemetry collector for personal projects.

## Shelly Cloud energy counters

The receiver converts [Gen1 meter totals](https://shelly-api-docs.shelly.cloud/gen1/)
from watt-minutes to watt-hours for `shelly.switch.energy`. Gen2 and later
devices already report watt-hours.

Older versions exported Gen1 readings at 60 times their actual Wh value.
Historical samples keep that scale. When comparing across the upgrade,
divide only the earlier Gen1 readings by 60 and check dashboard rate
calculations for an apparent counter reset at deployment.
