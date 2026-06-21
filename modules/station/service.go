package station

import (
	"encoding/json"
	"errors"
	"mrt-schedules/common/client"
	"net/http"
	"strings"
	"time"
)

type Service interface {
	GetAllStation() (response []StationResponse, err error)
	CheckSchedulesByStation(id int) (response *ScheduleGroupedResponse, err error)
}

type service struct {
	client *http.Client
}

func NewService() Service {
	return &service {
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *service) GetAllStation() (response []StationResponse, err error) {
	
	url := "https://beweb-dev.jakartamrt.co.id/middleware/api/datum?fields[]=id&fields[]=slug&fields[]=name&filters[field][slug]=stasiun&locale=id"

	byteResponse, err := client.DoRequest(s.client, url)
	if err != nil {
		return
	}

	var wrapper APIWrapper

	err = json.Unmarshal(byteResponse, &wrapper)
	if err != nil {
		return
	}

	for _, item := range wrapper.Data {
		response = append(response, StationResponse{
			Id: item.Id,
			Name: item.Name,
		})
	}

	return 
} 

func (s *service) CheckSchedulesByStation(id int) (response *ScheduleGroupedResponse, err error) {
	url := "https://beweb-dev.jakartamrt.co.id/middleware/api/datum?filters[field][slug]=stasiun&locale=id"

	byteResponse, err := client.DoRequest(s.client, url)
	if err != nil {
		return
	}

	var wrapper APIWrapper

	err = json.Unmarshal(byteResponse, &wrapper)
	if err != nil {
		return
	}

	var stationSelected *Station

	for _, item := range wrapper.Data {
		if item.Id == id {
			stationSelected = &item
			break
		}
	}

	if stationSelected == nil {
		err = errors.New("station not found")
		return
	}

	if stationSelected.Object == nil || stationSelected.Object.Schedule == nil {
		err = errors.New("schedule not available for this station")
		return
	}

	response, err = ConvertDataToResponses(stationSelected.Name, stationSelected.Object.Schedule)
	if err != nil {
		return
	}

	return
}


func ConvertDataToResponses(stationName string, schedule *StationSchedule) (response *ScheduleGroupedResponse, err error) {
    // inisialisasi struct response
    response = &ScheduleGroupedResponse{
        StationName: stationName,
    }

    scheduleWeekdaysParsed, err := ConvertScheduleToTimeFormat(schedule.WeekdaysStart)
    if err != nil {
        return
    }

    scheduleWeekendsParsed, err := ConvertScheduleToTimeFormat(schedule.WeekendsStart)
    if err != nil {
        return
    }

    // loop weekdays
    for _, item := range scheduleWeekdaysParsed {
        if item.Format("15:04") > time.Now().Format("15:04") {
            response.Weekdays = append(response.Weekdays, item.Format("15:04"))
        }
    }

    // loop weekends
    for _, item := range scheduleWeekendsParsed {
        if item.Format("15:04") > time.Now().Format("15:04") {
            response.Weekends = append(response.Weekends, item.Format("15:04"))
        }
    }

    return
}

func ConvertScheduleToTimeFormat(schedule string) (response []time.Time, err error) {
	var (
		parsedTime time.Time
		schedules  = strings.Split(schedule, ";")
	)

	for _, item := range schedules {
		trimmedTime := strings.TrimSpace(item)
		if trimmedTime == "" {
			continue
		}

		parsedTime, err = time.Parse("15:04:05", trimmedTime)
		if err != nil {
			err = errors.New("invalid time format " + trimmedTime)
			return
		}

		response = append(response, parsedTime)
	}

	return
}
