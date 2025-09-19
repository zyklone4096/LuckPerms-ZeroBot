package misc

const PathHealth = "/health"

type HealthResponse struct {
	Health  bool `json:"health"`
	Details bool `json:"details"`
}

type HealthDetails struct {
	StorageConnected bool    `json:"storageConnected"`
	StoragePing      bool    `json:"storagePing"`
	Reason           *string `json:"reason"`
}
