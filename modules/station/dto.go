package station

// APIWrapper membungkus response API: {"data": [...]}
type APIWrapper struct {
	Data []Station `json:"data"`
}

type Station struct {
	Id     int            `json:"id"`
	Name   string         `json:"name"`
	Object *StationObject `json:"object"`
}

type StationObject struct {
	Schedule *StationSchedule `json:"schedule"`
}

type ScheduleGroupedResponse struct {
    StationName string   `json:"stationName"`
    Weekdays    []string `json:"weekdays"`
    Weekends    []string `json:"weekends"`
}

type StationSchedule struct {
	Start          string `json:"start"`
	WeekdaysStart  string `json:"weekdaysStart"`
	WeekendsStart  string `json:"weekendsStart"`
}

type StationResponse struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type ScheduleResponse struct {
	StationName string `json:"station"`
	Time        string `json:"time"`
}