package steam

import "fmt"

type SteamFault struct {
	Code     string
	Pressure float64
	Detail   string
}

func (f *SteamFault) Error() string {
	if f == nil {
		return "steam fault: <nil>"
	}
	return fmt.Sprintf("steam fault %s at %.2f bar: %s", f.Code, f.Pressure, f.Detail)
}

type Reading struct {
	Pressure    float64
	Temperature float64
	Stable      bool
}

func Inspect(reading Reading) error {
	if reading.Pressure < 1.2 {
		return &SteamFault{Code: "low_pressure", Pressure: reading.Pressure, Detail: "pressure below conditioning threshold"}
	}
	if reading.Pressure > 5.5 {
		return &SteamFault{Code: "high_pressure", Pressure: reading.Pressure, Detail: "pressure exceeds regulator range"}
	}
	if reading.Temperature < 100 || !reading.Stable {
		return &SteamFault{Code: "unstable_supply", Pressure: reading.Pressure, Detail: "steam supply is not stable"}
	}
	var fault *SteamFault
	return fault
}

func HealthyReading() Reading {
	return Reading{Pressure: 3.2, Temperature: 146, Stable: true}
}

func FaultCode(err error) string {
	fault, ok := err.(*SteamFault)
	if !ok || fault == nil {
		return ""
	}
	return fault.Code
}
