package service

import (
	"fmt"
	"time"

	"github.com/LuckyKuang/sub2api-plus/internal/pkg/timezone"
)

func (d *AnnualReportData) complete(site *AnnualDistribution) {
	t := &d.Totals
	t.ActiveDays = len(d.Daily)
	var weekday [7]int64
	var previous time.Time
	var run int
	var requests int64
	for i, day := range d.Daily {
		date, _ := time.ParseInLocation(time.DateOnly, day.Date, timezone.Location())
		w := date.Weekday()
		weekday[w] += day.Requests
		if w == time.Saturday || w == time.Sunday {
			d.WeekdayVsWeekend.WeekendRequests += day.Requests
		} else {
			d.WeekdayVsWeekend.WeekdayRequests += day.Requests
		}
		if !previous.AddDate(0, 0, 1).Equal(date) {
			run = 0
			requests = 0
		}
		run++
		requests += day.Requests
		if run > t.LongestStreak {
			t.LongestStreak = run
			t.LongestStreakStart = d.Daily[i-run+1].Date
			t.LongestStreakEnd = day.Date
			t.LongestStreakRequests = requests
		}
		previous = date
	}
	for i, n := range weekday {
		if n > weekday[d.WeekdayVsWeekend.BusiestWeekday] {
			d.WeekdayVsWeekend.BusiestWeekday = i
		}
	}
	hours := make([]AnnualHour, 24)
	for i := range hours {
		hours[i].Hour = i
	}
	for _, hour := range d.Hourly {
		hours[hour.Hour] = hour
	}
	d.Hourly = hours
	months := make([]AnnualMonth, 12)
	for i := range months {
		months[i].Month = i + 1
	}
	for _, month := range d.Monthly {
		months[month.Month-1] = month
	}
	d.Monthly = months
	d.Percentiles = AnnualPercentiles{
		Days: annualPercentile(site.Days, int64(t.ActiveDays)), Requests: annualPercentile(site.Requests, t.Requests),
		Tokens: annualPercentile(site.Tokens, t.Tokens), Models: annualPercentile(site.Models, int64(d.ModelCount)),
	}
	d.Persona = d.persona()
	d.Quiz = d.quiz()
}

func (d *AnnualReportData) persona() AnnualPersona {
	t, p, b, m := d.Totals, d.Percentiles, d.GotoccBond, d.Multimodal
	result := AnnualPersona{PrimaryMetric: "days", Tags: []string{}}
	best := p.Days
	if p.Requests > best {
		best = p.Requests
		result.PrimaryMetric = "requests"
	}
	if p.Tokens > best {
		best = p.Tokens
		result.PrimaryMetric = "tokens"
	}
	if p.Models > best {
		best = p.Models
		result.PrimaryMetric = "models"
	}
	var night, dawn int64
	peak := 0
	for h, bucket := range d.Hourly {
		if h < 6 {
			night += bucket.Requests
		} else if h < 9 {
			dawn += bucket.Requests
		}
		if bucket.Requests > d.Hourly[peak].Requests {
			peak = h
		}
	}
	owl := night*3 >= t.Requests
	early := dawn*3 >= t.Requests
	deep := t.DeepThinkingRequests*3 >= t.Requests
	cache := t.CacheHitRate >= 75
	switch {
	case t.Requests < 5:
		result.Code = "first_spark"
	case owl:
		result.Code = "midnight_architect"
	case early:
		result.Code = "dawn_voyager"
	case m.ImageCount+m.VideoCount >= t.Requests/2:
		result.Code = "multimodal_artisan"
	case d.Team != nil && d.Team.MyTeamRequests*2 >= t.Requests:
		result.Code = "team_catalyst"
	case t.LongestStreak >= 30:
		result.Code = "streak_keeper"
	case deep:
		result.Code = "deep_thinker"
	case cache:
		result.Code = "cache_alchemist"
	case d.ModelCount >= 10:
		result.Code = "model_polymath"
	case t.AvgTTFTMS > 0 && t.AvgTTFTMS < 500:
		result.Code = "speed_runner"
	case t.WSRequests*3 >= t.Requests:
		result.Code = "wave_chaser"
	default:
		result.Code = "token_sculptor"
	}
	for _, tag := range []struct {
		match bool
		name  string
	}{
		{owl, "night_owl"}, {early, "early_bird"}, {d.WeekdayVsWeekend.WeekendRequests*2 > t.Requests, "weekend_warrior"},
		{cache, "cache_master"}, {deep, "deep_reasoner"}, {d.ModelCount >= 5, "model_explorer"}, {t.WSRequests > 0, "ws_pioneer"},
		{m.ImageCount > 0, "image_maker"}, {m.VideoCount > 0, "video_director"}, {d.Team != nil, "team_player"},
		{b.CheckinDays >= 7, "checkin_devotee"}, {b.EasterEggFinds > 0, "mascot_hunter"}, {b.WelfareDoubledCount > 0, "lucky_doubler"}, {b.InvitedFriends > 0, "spark_spreader"},
	} {
		if tag.match {
			result.Tags = append(result.Tags, tag.name)
			if len(result.Tags) == 3 {
				break
			}
		}
	}
	profile := &result.MelodyProfile
	profile.Tempo = 76 + 28*t.ActiveDays/365
	switch {
	case peak < 5 || peak >= 23:
		profile.Mode = "midnight"
	case peak < 9:
		profile.Mode = "dawn"
	case peak < 18:
		profile.Mode = "daylight"
	default:
		profile.Mode = "dusk"
	}
	for i, month := range d.Monthly {
		profile.Notes[i] = int((month.Requests + month.Tokens%8) % 8)
	}
	return result
}

func (d *AnnualReportData) quiz() AnnualQuiz {
	// Only offer a model question if there are two real alternatives and one clear winner.
	q := AnnualQuiz{Options: make([]string, 3), AnswerIndex: int(d.Totals.Requests % 3)}
	switch {
	case len(d.TopModels) >= 3 && d.TopModels[0].Requests > d.TopModels[1].Requests:
		q.Kind = "top_model"
		for i, model := range d.TopModels[:3] {
			q.Options[(q.AnswerIndex+i)%3] = model.Name
		}
	case len(d.Daily) >= 3:
		q.Kind = "busiest_month"
		peak := 0
		for i, m := range d.Monthly {
			if m.Requests > d.Monthly[peak].Requests {
				peak = i
			}
		}
		for i, delta := range []int{0, 4, 8} {
			q.Options[(q.AnswerIndex+i)%3] = fmt.Sprintf("%d月", (peak+delta)%12+1)
		}
	default:
		q.Kind = "peak_hour"
		peak := 0
		for i, h := range d.Hourly {
			if h.Requests > d.Hourly[peak].Requests {
				peak = i
			}
		}
		for i, delta := range []int{0, 8, 16} {
			q.Options[(q.AnswerIndex+i)%3] = fmt.Sprintf("%02d:00", (peak+delta)%24)
		}
	}
	q.FactValue = q.Options[q.AnswerIndex]
	return q
}
