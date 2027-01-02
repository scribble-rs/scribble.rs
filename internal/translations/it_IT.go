package translations

func initItalianTranslation() *Translation {
	translation := createTranslation()

	translation.put("requires-js", "Questo sito web richiede JavaScript per funzionare correttamente.")

	translation.put("start-the-game", "Pronti a giocare!")
	translation.put("force-start", "Avvio forzato")
	translation.put("force-restart", "Riavvio forzato")
	translation.put("game-not-started-title", "La partita non è ancora iniziata")
	translation.put("waiting-for-host-to-start", "Attendi che l'organizzatore della stanza avvii la partita.")
	translation.put("click-to-homepage", "Clicca qui per tornare alla pagina iniziale")

	translation.put("now-spectating-title", "Ora sei uno spettatore")
	translation.put("now-spectating-text", "Puoi uscire dalla modalità spettatore premendo il pulsante con l'occhio in alto.")
	translation.put("now-participating-title", "Ora stai partecipando")
	translation.put("now-participating-text", "Puoi attivare la modalità spettatore premendo il pulsante con l'occhio in alto.")

	translation.put("spectation-requested-title", "Modalità spettatore richiesta")
	translation.put("spectation-requested-text", "Diventerai uno spettatore al termine di questo turno.")
	translation.put("participation-requested-title", "Partecipazione richiesta")
	translation.put("participation-requested-text", "Inizierai a partecipare al termine di questo turno.")

	translation.put("spectation-request-cancelled-title", "Richiesta della modalità spettatore annullata")
	translation.put("spectation-request-cancelled-text", "La tua richiesta di passare alla modalità spettatore è stata annullata. Continuerai a partecipare.")
	translation.put("participation-request-cancelled-title", "Richiesta di partecipazione annullata")
	translation.put("participation-request-cancelled-text", "La tua richiesta di partecipazione è stata annullata. Continuerai a essere uno spettatore.")

	translation.put("round", "Turno")
	translation.put("toggle-soundeffects", "Attiva o disattiva gli effetti sonori")
	translation.put("toggle-pen-pressure", "Attiva o disattiva la sensibilità alla pressione della penna")
	translation.put("change-your-name", "Soprannome")
	translation.put("randomize", "Genera casualmente")
	translation.put("apply", "Applica")
	translation.put("save", "Salva")
	translation.put("toggle-fullscreen", "Attiva o disattiva la modalità a schermo intero")
	translation.put("toggle-spectate", "Attiva o disattiva la modalità spettatore")
	translation.put("show-help", "Mostra la guida")
	translation.put("votekick-a-player", "Vota per espellere un giocatore")

	translation.put("last-turn", "(Ultimo turno: %s)")

	translation.put("drawer-kicked", "Poiché il giocatore espulso stava disegnando, nessuno riceverà punti in questo turno.")
	translation.put("self-kicked", "Sei stato espulso")
	translation.put("kick-vote", "(%s/%s) giocatori hanno votato per espellere %s.")
	translation.put("player-kicked", "Il giocatore è stato espulso.")
	translation.put("owner-change", "%s è il nuovo proprietario della stanza.")

	translation.put("change-lobby-settings-tooltip", "Modifica le impostazioni della stanza")
	translation.put("change-lobby-settings-title", "Impostazioni della stanza")
	translation.put("lobby-settings-changed", "Impostazioni della stanza modificate")
	translation.put("advanced-settings", "Impostazioni avanzate")
	translation.put("chill", "Rilassata")
	translation.put("competitive", "Competitiva")
	translation.put("chill-alt", "La velocità viene premiata, ma non è un problema se sei un po' più lento.\nIl punteggio di base è piuttosto alto, quindi pensa soprattutto a divertirti!")
	translation.put("competitive-alt", "Più sei veloce, più punti otterrai.\nIl punteggio di base è molto più basso e diminuisce più rapidamente.")
	translation.put("score-calculation", "Calcolo del punteggio")
	translation.put("word-language", "Lingua")
	translation.put("drawing-time-setting", "Tempo per disegnare")
	translation.put("rounds-setting", "Turni")
	translation.put("max-players-setting", "Numero massimo di giocatori")
	translation.put("public-lobby-setting", "Stanza pubblica")
	translation.put("custom-words", "Parole personalizzate")
	translation.put("custom-words-info", "Inserisci le parole aggiuntive separandole con delle virgole")
	translation.put("custom-words-placeholder", "Inserisci, qui, le, parole, separate, da, virgole")
	translation.put("custom-words-per-turn-setting", "Parole personalizzate per turno")
	translation.put("players-per-ip-limit-setting", "Limite di giocatori per indirizzo IP")
	translation.put("words-per-turn-setting", "Parole per turno")
	translation.put("save-settings", "Salva le impostazioni")
	translation.put("input-contains-invalid-data", "I dati inseriti contengono valori non validi:")
	translation.put("please-fix-invalid-input", "Correggi i dati non validi e riprova.")
	translation.put("create-lobby", "Crea una stanza")
	translation.put("create-public-lobby", "Crea una stanza pubblica")
	translation.put("create-private-lobby", "Crea una stanza privata")
	translation.put("no-lobbies-yet", "Non ci sono ancora stanze disponibili.")
	translation.put("lobby-full", "Spiacenti, la stanza è piena.")
	translation.put("lobby-ip-limit-exceeded", "Spiacenti, hai superato il numero massimo di connessioni consentite per indirizzo IP.")
	translation.put("lobby-open-tab-exists", "Sembra che tu abbia già una scheda aperta per questa stanza.")
	translation.put("lobby-doesnt-exist", "La stanza richiesta non esiste")

	translation.put("refresh", "Aggiorna")
	translation.put("join-lobby", "Entra nella stanza")

	translation.put("message-input-placeholder", "Scrivi qui le tue risposte e i tuoi messaggi")

	translation.put("word-choice-warning", "Parola assegnata automaticamente se non scegli in tempo")
	translation.put("choose-a-word", "Scegli una parola")
	translation.put("waiting-for-word-selection", "In attesa della scelta della parola")
	// Questa stringa non utilizza %s perché una parte del testo deve essere in grassetto.
	translation.put("is-choosing-word", "sta scegliendo una parola.")

	translation.put("close-guess", "'%s' è molto vicino alla risposta corretta.")
	translation.put("correct-guess", "Hai indovinato la parola!")
	translation.put("correct-guess-other-player", "'%s' ha indovinato la parola.")
	translation.put("round-over", "Turno terminato, non è stata scelta alcuna parola.")
	translation.put("round-over-no-word", "Turno terminato, la parola era '%s'.")
	translation.put("game-over-win", "Congratulazioni, hai vinto!")
	translation.put("game-over-tie", "È un pareggio!")
	translation.put("game-over", "Ti sei classificato al %s° posto con %s punti")
	translation.put("drawer-disconnected", "Il turno è terminato in anticipo perché il disegnatore si è disconnesso.")
	translation.put("guessers-disconnected", "Il turno è terminato in anticipo perché i giocatori che dovevano indovinare si sono disconnessi.")
	translation.put("word-hint-revealed", "È stato rivelato un indizio sulla parola!")

	translation.put("change-active-color", "Cambia il colore attivo")
	translation.put("use-pencil", "Usa la matita")
	translation.put("use-eraser", "Usa la gomma")
	translation.put("use-fill-bucket", "Usa il secchiello (riempie l'area selezionata con il colore scelto)")
	translation.put("change-pencil-size-to", "Imposta la dimensione della matita o della gomma su %s")
	translation.put("clear-canvas", "Cancella il disegno")
	translation.put("undo", "Annulla l'ultima modifica effettuata (non funziona dopo \""+translation.Get("clear-canvas")+"\")")

	translation.put("connection-lost", "Connessione persa!")
	translation.put("connection-lost-text", "Tentativo di riconnessione"+
		" ...\n\nAssicurati che la tua connessione Internet funzioni correttamente.\nSe il "+
		"problema persiste, contatta l'amministratore del sito.")
	translation.put("error-connecting", "Errore di connessione al server")
	translation.put("error-connecting-text",
		"Scribble.rs non è riuscito a stabilire una connessione socket.\n\nSebbene la tua "+
			"connessione Internet sembri funzionare, il server\noppure il firewall potrebbe "+
			"non essere configurato correttamente.\n\nPer riprovare, ricarica la pagina.")
	translation.put("message-too-long", "Il tuo messaggio è troppo lungo.")
	translation.put("server-shutting-down-title", "Arresto del server")
	translation.put("server-shutting-down-text", "Spiacenti, il server sta per essere arrestato. Ti invitiamo a tornare più tardi.")

	// Finestra di dialogo della guida
	translation.put("controls", "Comandi")
	translation.put("pencil", "Matita")
	translation.put("eraser", "Gomma")
	translation.put("fill-bucket", "Secchiello")
	translation.put("switch-pencil-sizes", "Dimensioni degli strumenti")
	translation.put("undo-help-message", "Annulla")

	// Termini generici
	// "close" nel senso di chiudere una finestra
	translation.put("close", "Chiudi")
	translation.put("no", "No")
	translation.put("yes", "Sì")
	translation.put("system", "Sistema")
	translation.put("confirm", "OK")
	translation.put("ready", "Pronto")
	translation.put("join", "Partecipa")
	translation.put("ongoing", "In corso")
	translation.put("game-over-lobby", "Partita terminata")

	translation.put("source-code", "Codice sorgente")
	translation.put("help", "Guida")
	translation.put("submit-feedback", "Invia un commento")
	translation.put("stats", "Stato")

	translation.put("forbidden", "Accesso negato")

	RegisterTranslation("it", translation)

	return translation
}
