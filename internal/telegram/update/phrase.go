package update

func dignityLabel(length int64) string {
	switch {
	case length <= 0:
		return "фантом"
	case length <= 5:
		return "малыш"
	case length <= 15:
		return "писюн"
	case length <= 30:
		return "пипидастр"
	case length <= 60:
		return "дрын"
	default:
		return "исполин"
	}
}
