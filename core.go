// Core of ARA 1188 Loneliness Support (Apoio de Solidão).
package main

import (
	"fmt"
	"sort"
)

type Person struct {
	Name            string  `json:"name"`
	Closeness       float64 `json:"closeness"`
	LastContactDays int     `json:"last_contact_days"`
	Channel         string  `json:"channel"`
}
type Checkin struct {
	Intensity     float64  `json:"intensity"`
	Energy        float64  `json:"energy"`
	Preference    string   `json:"preference"`
	TrustedPerson bool     `json:"trusted_person"`
	SafeNow       bool     `json:"safe_now"`
	People        []Person `json:"people"`
}
type Ranked struct {
	Name            string  `json:"name"`
	Channel         string  `json:"channel"`
	LastContactDays int     `json:"last_contact_days"`
	Score           float64 `json:"score"`
}
type Breathing struct {
	Inhale int `json:"inhale"`
	Hold   int `json:"hold"`
	Exhale int `json:"exhale"`
	Cycles int `json:"cycles"`
}
type Support struct {
	Level     string    `json:"level"`
	Steps     []string  `json:"steps"`
	Reconnect []Ranked  `json:"reconnect"`
	Breathing Breathing `json:"breathing"`
}

func DemoCheckin() Checkin {
	return Checkin{Intensity: 6, Energy: 4, Preference: "message", TrustedPerson: true, SafeNow: true,
		People: []Person{
			{"Marina", 5, 21, "message"}, {"Rafael", 4, 9, "call"},
			{"Lúcia", 3, 34, "visit"}, {"Tomás", 2, 3, "message"}}}
}

func SupportPlan(in Checkin) (Support, error) {
	if in.Intensity < 0 || in.Intensity > 10 || in.Energy < 0 || in.Energy > 10 {
		return Support{}, fmt.Errorf("intensity and energy must be 0-10")
	}
	switch in.Preference {
	case "message", "call", "walk", "quiet", "":
	default:
		return Support{}, fmt.Errorf("preference must be message|call|walk|quiet")
	}
	level := "steady"
	switch {
	case !in.SafeNow:
		level = "urgent"
	case in.Intensity >= 7:
		level = "heavy"
	case in.Intensity >= 4:
		level = "tender"
	}
	steps := []string{}
	if level == "urgent" {
		steps = append(steps, "urgent")
	}
	steps = append(steps, "breathe", "water")
	if in.Preference == "walk" && in.Energy >= 3 {
		steps = append(steps, "walk")
	}
	if len(in.People) > 0 {
		steps = append(steps, "message_now")
	}
	if in.TrustedPerson && in.Intensity >= 5 {
		steps = append(steps, "trusted")
	}
	steps = append(steps, "routine")
	if in.Intensity >= 7 {
		steps = append(steps, "professional")
	}
	ranked := make([]Ranked, 0, len(in.People))
	for _, p := range in.People {
		if p.Closeness < 0 || p.Closeness > 5 || p.LastContactDays < 0 {
			return Support{}, fmt.Errorf("closeness must be 0-5 and days >= 0")
		}
		days := p.LastContactDays
		if days > 30 {
			days = 30
		}
		ranked = append(ranked, Ranked{p.Name, p.Channel, p.LastContactDays, p.Closeness*10 + float64(days)})
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].Score > ranked[j].Score })
	return Support{Level: level, Steps: steps, Reconnect: ranked,
		Breathing: Breathing{4, 4, 6, 6}}, nil
}
