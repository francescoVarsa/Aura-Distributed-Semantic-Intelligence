package utils

func SplitTextSmart(text string, chunkSize int) []string {
	var chunks []string
	runes := []rune(text)

	for len(runes) > 0 {
		// Se il testo rimanente è più piccolo del chunk, prendilo tutto
		if len(runes) <= chunkSize {
			chunks = append(chunks, string(runes))
			break
		}

		// Cerchiamo un punto o un a capo tornando indietro dal limite del chunk
		lookBack := chunkSize
		found := false

		// Cerchiamo un separatore negli ultimi 100 caratteri del chunk per non farlo troppo corto
		for i := lookBack; i > lookBack-100 && i > 0; i-- {
			if runes[i] == '.' || runes[i] == '\n' || runes[i] == '?' {
				// Trovato! Tagliamo qui (includendo il segno di punteggiatura)
				chunks = append(chunks, string(runes[:i+1]))
				runes = runes[i+1:]
				found = true
				break
			}
		}

		// Se non troviamo punteggiatura, cerchiamo almeno uno spazio per non tagliare una parola
		if !found {
			for i := lookBack; i > 0; i-- {
				if runes[i] == ' ' {
					chunks = append(chunks, string(runes[:i]))
					runes = runes[i+1:]
					found = true
					break
				}
			}
		}

		// Caso estremo: nessuna punteggiatura e nessuno spazio (taglio netto)
		if !found {
			chunks = append(chunks, string(runes[:chunkSize]))
			runes = runes[chunkSize:]
		}
	}
	return chunks
}
