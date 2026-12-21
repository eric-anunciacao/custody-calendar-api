package rules

import (
	"context"
	"fmt"

	"custody-calendar-api/internal/domain"
)

// BirthdayRule registra os aniversários:
//   - PAI  -> responsável PAI
//   - MÃE  -> responsável MÃE
//   - FILHO -> ano par: PAI | ano ímpar: MÃE (domain.BirthdayParentForEvenOddYear)
//
// O aniversário sobrepõe apenas o próprio dia, inclusive dentro das
// férias (a VacationRule já quebrou o bloco ao redor dele).
type BirthdayRule struct{}

func (BirthdayRule) Name() string { return "aniversarios" }

func (BirthdayRule) Apply(ctx context.Context, b *Builder) error {
	for _, bd := range b.AllBirthdays() {
		bDate := b.Date(bd.Month, bd.Day)
		_, vacLabel, inVacation := b.VacationParentFor(bDate)
		assigned := bd.Owner.AssignedParent(b.Year)

		var notes string
		switch bd.Owner {
		case domain.BirthdayOwnerFather:
			notes = "Aniversário do Pai"
		case domain.BirthdayOwnerMother:
			notes = "Aniversário da Mãe"
		default:
			notes = "Aniversário do filho"
		}

		if inVacation {
			notes = fmt.Sprintf("Sobrepõe %s apenas neste dia; %s", vacLabel, notes)
		}

		label := "Aniversário"
		if bd.Person != "" {
			label = fmt.Sprintf("Aniversário - %s", bd.Person)
		}

		b.Add(domain.CalendarEvent{
			StartDate:  bDate,
			EndDate:    bDate,
			Type:       domain.EventTypeBirthday,
			Title:      label,
			Assigned:   assigned,
			Notes:      notes,
			IsOverride: true,
		})
	}
	return nil
}
