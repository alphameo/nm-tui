package models

import (
	"github.com/alphameo/lazynet/internal/domain"
	"github.com/alphameo/lazynet/internal/ui/styles"
)

func ConvertNetworkMode(mode domain.NetworkMode) string {
	switch mode {
	case domain.NetworkAccessPoint:
		return styles.SymbolAccessPoint
	case domain.NetworkInfra:
		return styles.SymbolInfra
	case domain.NetworkMesh:
		return styles.SymbolMesh
	case domain.NetworkAdHoc:
		return styles.SymbolAdHoc
	default:
		return "?"
	}
}

func convertAvailableNetwork(record domain.AvailableNetwork) AvailableNetwork {
	return AvailableNetwork{
		SSID:          record.SSID,
		Active:        record.Active,
		SecurityMode:  record.SecurityMode,
		Signal:        record.Signal,
		Band:          record.Band,
		Rate:          record.Rate,
		LookingDevice: record.LookingDevice,
		NetworkMode:   record.NetworkMode,
	}
}

func convertAvailableNetworks(records []domain.AvailableNetwork) []AvailableNetwork {
	out := make([]AvailableNetwork, len(records))
	for i, record := range records {
		out[i] = convertAvailableNetwork(record)
	}
	return out
}

func convertNetworkProfileShort(record domain.NetworkProfileShort) NetworkProfileShort {
	return NetworkProfileShort{
		Name:   record.Name,
		UUID:   record.UUID,
		SSID:   record.SSID,
		Active: record.Active,
		Mode:   ConvertNetworkMode(record.Mode),
	}
}

func convertNetworkProfileShorts(records []domain.NetworkProfileShort) []NetworkProfileShort {
	out := make([]NetworkProfileShort, len(records))
	for i, record := range records {
		out[i] = convertNetworkProfileShort(record)
	}
	return out
}
