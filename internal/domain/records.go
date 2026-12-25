package domain

type ConnectivityStatus int

const (
	ConnectivityNil ConnectivityStatus = iota
	ConnectivityNone
	ConnectivityPortal
	ConnectivityLimited
	ConnectivityFull
	ConnectivityUnknown
)

func (c ConnectivityStatus) String() string {
	switch c {
	case ConnectivityNone:
		return "None"
	case ConnectivityPortal:
		return "Portal"
	case ConnectivityLimited:
		return "Limited"
	case ConnectivityFull:
		return "Full"
	case ConnectivityUnknown:
		return "Unknown"
	default:
		return "Undefined"
	}
}

type NetworkDevice struct {
	Device     string
	Type       string
	State      string
	Connection string
}

type AvailableNetwork struct {
	SSID          string
	Active        bool
	SecurityMode  string
	Signal        int
	Band          float64
	Rate          float64
	LookingDevice string
	NetworkMode   NetworkMode
}

type NetworkProfileShort struct {
	Name   string
	UUID   string
	SSID   string
	Active bool
	Mode   NetworkMode
}

type NetworkMode int

const (
	NetworkNil NetworkMode = iota
	NetworkAccessPoint
	NetworkInfra
	NetworkMesh
	NetworkAdHoc
)

func (m NetworkMode) String() string {
	switch m {
	case NetworkAccessPoint:
		return "Access Point"
	case NetworkInfra:
		return "Infrastructure"
	case NetworkMesh:
		return "Mesh"
	case NetworkAdHoc:
		return "AdHoc"
	default:
		return "Undefined"
	}
}

type NetworkProfile struct {
	Name                string
	SSID                string
	Password            string
	Active              bool
	Autoconnect         bool
	AutoconnectPriority int
	Mode                NetworkMode
	Hidden              bool
	UUID                string
}

type UpdateNetworkProfile struct {
	Name                string
	Password            string
	Autoconnect         bool
	AutoconnectPriority int
}

type RadioStatus struct {
	EnabledWifi bool
	EnabledWWAN bool
}
