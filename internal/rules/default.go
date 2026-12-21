package rules

// DefaultRules devolve o conjunto de regras do acordo de convivência
// atual, na ordem de precedência:
//
//  1. Férias — blocos de janeiro e julho (feriados ignorados dentro
//     deles; aniversários quebram o bloco).
//  2. Aniversários — sobrepõem apenas o próprio dia.
//  3. Natal — sobrepõe todas as demais regras no período.
//  4. Fins de semana e feriados — alternâncias semanais e por feriado,
//     com ajustes de Dia das Mães e Dia dos Pais.
//
// Para adaptar o cronograma a outra realidade, monte a sua própria
// lista: substitua uma regra, mude a ordem (precedência) ou acrescente
// regras novas, e passe a lista ao caso de uso com WithRules.
func DefaultRules() []Rule {
	return []Rule{
		VacationRule{},
		BirthdayRule{},
		ChristmasRule{},
		WeekendHolidayRule{},
	}
}
