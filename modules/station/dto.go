package station

type Station struct {
	Id   string `json:"nid"`
	Name string `json:"title"`
}

type StationResponse struct {
	Id   string `json:"id"`
	Name string `json:"title"`
}

type Schedule struct {
	StationId          string `json:"id"`
	StationName        string `json:"title"`
	ScheduleBundaranHI string `json:"weekdaysEnd"`
	ScheduleLebakBulus string `json:"weekendsStart"`
}

type ScheduleResponse struct {
	StationName string `json:"station"`
	Time        string `json:"time"`
}
