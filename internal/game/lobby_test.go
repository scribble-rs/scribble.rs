package game

import (
	"encoding/json"
	"reflect"
	"testing"
	"testing/synctest"
	"time"
	"unsafe"

	"github.com/gofrs/uuid/v5"
	"github.com/lxzan/gws"
	"github.com/scribble-rs/scribble.rs/internal/sanitize"
	"github.com/stretchr/testify/require"
)

func createLobbyWithDemoPlayers(playercount int) *Lobby {
	owner := &Player{}
	lobby := &Lobby{
		OwnerID: owner.ID,
	}
	for range playercount {
		lobby.players = append(lobby.players, &Player{
			Connected: true,
		})
	}

	return lobby
}

func noOpWriteObject(_ *Player, _ any) error {
	return nil
}

func noOpWritePreparedMessage(_ *Player, _ *gws.Broadcaster) error {
	return nil
}

func Test_Locking(t *testing.T) {
	t.Parallel()

	lobby := &Lobby{}
	lobby.mutex.Lock()
	if lobby.mutex.TryLock() {
		t.Error("Mutex shouldn't be acquiredable at this point")
	}
}

func Test_CalculateVotesNeededToKick(t *testing.T) {
	t.Parallel()

	expectedResults := map[int]int{
		// Kinda irrelevant since you can't kick yourself, but who cares.
		1:  2,
		2:  2,
		3:  2,
		4:  2,
		5:  3,
		6:  3,
		7:  4,
		8:  4,
		9:  5,
		10: 5,
	}

	for playerCount, expctedRequiredVotes := range expectedResults {
		lobby := createLobbyWithDemoPlayers(playerCount)
		result := calculateVotesNeededToKick(lobby)
		if result != expctedRequiredVotes {
			t.Errorf("Error. Necessary vote amount was %d, but should've been %d", result, expctedRequiredVotes)
		}
	}
}

func Test_RemoveAccents(t *testing.T) {
	t.Parallel()

	expectedResults := map[string]string{
		"é":     "e",
		"É":     "E",
		"à":     "a",
		"À":     "A",
		"ç":     "c",
		"Ç":     "C",
		"ö":     "oe",
		"Ö":     "OE",
		"œ":     "oe",
		"\n":    "\n",
		"\t":    "\t",
		"\r":    "\r",
		"":      "",
		"·":     "·",
		"?:!":   "?:!",
		"ac-ab": "acab",
		//nolint:gocritic
		"ac - _ab-- ": "acab",
	}

	for k, v := range expectedResults {
		result := sanitize.CleanText(k)
		if result != v {
			t.Errorf("Error. Char was %s, but should've been %s", result, v)
		}
	}
}

func Test_simplifyText(t *testing.T) {
	t.Parallel()

	// We only test the replacement we do ourselves. We won't test
	// the "sanitize", or furthermore our expectations of it for now.

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "dash",
			input: "-",
			want:  "",
		},
		{
			name:  "underscore",
			input: "_",
			want:  "",
		},
		{
			name:  "space",
			input: " ",
			want:  "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := sanitize.CleanText(tt.input); got != tt.want {
				t.Errorf("simplifyText() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_recalculateRanks(t *testing.T) {
	t.Parallel()

	lobby := &Lobby{}
	lobby.players = append(lobby.players, &Player{
		ID:        uuid.Must(uuid.NewV4()),
		Score:     1,
		Connected: true,
	})
	lobby.players = append(lobby.players, &Player{
		ID:        uuid.Must(uuid.NewV4()),
		Score:     1,
		Connected: true,
	})
	recalculateRanks(lobby)

	rankPlayerA := lobby.players[0].Rank
	rankPlayerB := lobby.players[1].Rank
	if rankPlayerA != 1 || rankPlayerB != 1 {
		t.Errorf("With equal score, ranks should be equal. (A: %d; B: %d)",
			rankPlayerA, rankPlayerB)
	}

	lobby.players = append(lobby.players, &Player{
		ID:        uuid.Must(uuid.NewV4()),
		Score:     0,
		Connected: true,
	})
	recalculateRanks(lobby)

	rankPlayerA = lobby.players[0].Rank
	rankPlayerB = lobby.players[1].Rank
	if rankPlayerA != 1 || rankPlayerB != 1 {
		t.Errorf("With equal score, ranks should be equal. (A: %d; B: %d)",
			rankPlayerA, rankPlayerB)
	}

	rankPlayerC := lobby.players[2].Rank
	if rankPlayerC != 2 {
		t.Errorf("new player should be rank 2, since the previous two players had the same rank. (C: %d)", rankPlayerC)
	}
}

func Test_chillScoring_calculateGuesserScore(t *testing.T) {
	t.Parallel()

	score := ChillScoring.CalculateGuesserScoreInternal(0, 0, 120, time.Now().Add(115*time.Second).UnixMilli())
	if score >= ChillScoring.MaxScore() {
		t.Errorf("Score should have declined, but was bigger than or "+
			"equal to the max score. (LastScore: %d; MaxScore: %d)", score, ChillScoring.MaxScore())
	}

	lastDecline := -1
	for secondsLeft := 105; secondsLeft >= 5; secondsLeft -= 10 {
		roundEndTime := time.Now().Add(time.Duration(secondsLeft) * time.Second).UnixMilli()
		newScore := ChillScoring.CalculateGuesserScoreInternal(0, 0, 120, roundEndTime)
		if newScore > score {
			t.Errorf("Score with more time taken should be lower. (LastScore: %d; NewScore: %d)", score, newScore)
		}
		newDecline := score - newScore
		if lastDecline != -1 && newDecline > lastDecline {
			t.Errorf("Decline should get lower with time taken. (LastDecline: %d; NewDecline: %d)\n", lastDecline, newDecline)
		}
		score = newScore
		lastDecline = newDecline
	}
}

func Test_adjustableScoringAlgorithm_CalculateGuesserScoreIncludesBonus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name               string
		scoring            *adjustableScoringAlgorithm
		hintCount          int
		hintsLeft          int
		playerCount        int
		wantUnbonusedScore int
		wantGuesserAward   int
	}{
		{
			name:               "chill two-player game",
			scoring:            ChillScoring,
			hintCount:          2,
			hintsLeft:          2,
			playerCount:        2,
			wantUnbonusedScore: 251,
			wantGuesserAward:   263,
		},
		{
			name:               "competitive multiplayer game after a hint",
			scoring:            CompetitiveScoring,
			hintCount:          2,
			hintsLeft:          1,
			playerCount:        4,
			wantUnbonusedScore: 325,
			wantGuesserAward:   341,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			players := make([]*Player, test.playerCount)
			for i := range players {
				players[i] = &Player{Connected: true, State: Guessing}
			}
			synctest.Test(t, func(t *testing.T) {
				lobby := &Lobby{
					EditableLobbySettings: EditableLobbySettings{DrawingTime: 120},
					hintCount:             test.hintCount,
					hintsLeft:             test.hintsLeft,
					roundEndTime:          time.Now().Add(115 * time.Second).UnixMilli(),
					players:               players,
				}

				unbonusedScore, guesserAward := test.scoring.CalculateGuesserScore(lobby)
				require.Equal(t, test.wantUnbonusedScore, unbonusedScore)
				require.Equal(t, test.wantGuesserAward, guesserAward)
			})
		})
	}
}

func Test_handleMessage_threeCorrectGuessesAndOneDrawer(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		lobby := &Lobby{
			EditableLobbySettings: EditableLobbySettings{DrawingTime: 120, Rounds: 1},
			Round:                 1,
			State:                 Ongoing,
			ScoreCalculation:      ChillScoring,
			wordChoice:            []string{"apple"},
			lowercaser:            WordlistData["english"].Lowercaser(),
			WriteObject:           noOpWriteObject,
			WritePreparedMessage:  noOpWritePreparedMessage,
		}
		first := lobby.JoinPlayer("First")
		second := lobby.JoinPlayer("Second")
		third := lobby.JoinPlayer("Third")
		drawer := lobby.JoinPlayer("Drawer")
		drawer.State = Drawing
		for _, player := range lobby.players {
			player.Connected = true
		}
		require.NoError(t, lobby.selectWord(0))

		time.Sleep(5 * time.Second)
		handleMessage("apple", first, lobby)
		time.Sleep(5 * time.Second)
		handleMessage("apple", second, lobby)
		require.Zero(t, drawer.Score)

		time.Sleep(20 * time.Second)
		handleMessage("apple", third, lobby)

		require.Equal(t, GameOver, lobby.State)
		require.Equal(t, 263, first.Score)
		require.Equal(t, 256, second.Score)
		require.Equal(t, 231, third.Score)
		// The drawer receives the average of the unbonused scores 251, 244 and 220.
		require.Equal(t, 238, drawer.Score)
	})
}

func Test_handleNameChangeEvent(t *testing.T) {
	t.Parallel()

	lobby := &Lobby{}
	lobby.WriteObject = noOpWriteObject
	lobby.WritePreparedMessage = noOpWritePreparedMessage
	player := lobby.JoinPlayer("Kevin")

	handleNameChangeEvent(player, lobby, "Jim")

	expectedName := "Jim"
	if player.Name != expectedName {
		t.Errorf("playername didn't change; Expected %s, but was %s", expectedName, player.Name)
	}
}

func getUnexportedField(field reflect.Value) any {
	return reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem().Interface()
}

func Test_tickLogic_moreHintsThanRevealableCharacters(t *testing.T) {
	t.Parallel()

	lobby := &Lobby{
		EditableLobbySettings: EditableLobbySettings{DrawingTime: 120},
		State:                 Ongoing,
		wordChoice:            []string{"__é--"},
	}
	require.NoError(t, lobby.selectWord(0))
	require.Equal(t, 2, lobby.hintsLeft)

	// Both hints are due, but only the middle character can be revealed.
	lobby.roundEndTime = time.Now().Add(30 * time.Second).UnixMilli()
	require.True(t, lobby.tickLogic(nil))
	require.Equal(t, 'é', lobby.wordHints[2].Character)
	require.True(t, lobby.wordHints[2].Revealed)
	require.True(t, lobby.wordHintsShown[2].Revealed)
	require.Equal(t, 1, lobby.hintsLeft)

	done := make(chan bool, 1)
	go func() {
		done <- lobby.tickLogic(nil)
	}()
	select {
	case keepTicking := <-done:
		require.True(t, keepTicking)
		require.Equal(t, 1, lobby.hintsLeft)
	case <-time.After(time.Second):
		t.Fatal("tickLogic hung after all characters were revealed")
	}
}

func Test_wordSelectionEvent(t *testing.T) {
	t.Parallel()

	lobby := &Lobby{
		EditableLobbySettings: EditableLobbySettings{
			DrawingTime:  10,
			Rounds:       10,
			WordsPerTurn: 3,
		},
		words: []string{"abc", "def", "ghi"},
	}
	wordHintEvents := make(map[uuid.UUID][]*WordHint)
	var wordChoice []string
	lobby.WriteObject = func(_ *Player, message any) error {
		event, ok := message.(*Event)
		if ok {
			if event.Type == EventTypeYourTurn {
				yourTurn := event.Data.(*YourTurn)
				wordChoice = yourTurn.Words
			}
		}

		return nil
	}
	lobby.WritePreparedMessage = func(player *Player, message *gws.Broadcaster) error {
		data := getUnexportedField(reflect.ValueOf(message).Elem().FieldByName("payload")).([]byte)
		type event struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		var e event
		if err := json.Unmarshal(data, &e); err != nil {
			t.Fatal("error unmarshalling message", err)
		}

		t.Log(e.Type)
		if e.Type == "word-chosen" {
			var event WordChosen
			if err := json.Unmarshal(e.Data, &event); err != nil {
				t.Fatal("error unmarshalling word hints:", err)
			}
			wordHintEvents[player.ID] = event.Hints
		}
		return nil
	}

	drawer := lobby.JoinPlayer("Drawer")
	drawer.Connected = true
	lobby.OwnerID = drawer.ID

	if err := lobby.HandleEvent(EventTypeStart, nil, drawer); err != nil {
		t.Errorf("Couldn't start lobby: %s", err)
	}

	guesser := lobby.JoinPlayer("Guesser")
	guesser.Connected = true

	err := lobby.HandleEvent(EventTypeChooseWord, []byte(`{"data": 0}`), drawer)
	if err != nil {
		t.Errorf("Couldn't choose word: %s", err)
	}

	wordHintsForDrawer := wordHintEvents[drawer.ID]
	if len(wordHintsForDrawer) != 3 {
		t.Errorf("Word hints for drawer were of incorrect length; %d != %d", len(wordHintsForDrawer), 3)
	}

	for index, wordHint := range wordHintsForDrawer {
		if wordHint.Character == 0 {
			t.Error("Word hints for drawer contained invisible character")
		}

		if !wordHint.Underline {
			t.Error("Word hints for drawer contained not underlined character")
		}

		expectedRune := rune(wordChoice[0][index])
		if wordHint.Character != expectedRune {
			t.Errorf("Character at index %d was %c instead of %c", index, wordHint.Character, expectedRune)
		}
	}

	wordHintsForGuesser := wordHintEvents[guesser.ID]
	if len(wordHintsForGuesser) != 3 {
		t.Errorf("Word hints for guesser were of incorrect length; %d != %d", len(wordHintsForGuesser), 3)
	}

	for _, wordHint := range wordHintsForGuesser {
		if wordHint.Character != 0 {
			t.Error("Word hints for guesser contained visible character")
		}

		if !wordHint.Underline {
			t.Error("Word hints for guesser contained not underlined character")
		}
	}
}

func Test_kickDrawer(t *testing.T) {
	t.Parallel()

	lobby := &Lobby{
		EditableLobbySettings: EditableLobbySettings{
			DrawingTime:  10,
			Rounds:       10,
			WordsPerTurn: 3,
		},
		ScoreCalculation: ChillScoring,
		words:            []string{"a", "a", "a", "a", "a", "a", "a", "a", "a", "a", "a", "a", "a", "a", "a", "a"},
	}
	lobby.WriteObject = noOpWriteObject
	lobby.WritePreparedMessage = noOpWritePreparedMessage

	marcel := lobby.JoinPlayer("marcel")
	marcel.Connected = true
	lobby.OwnerID = marcel.ID

	kevin := lobby.JoinPlayer("kevin")
	kevin.Connected = true
	chantal := lobby.JoinPlayer("chantal")
	chantal.Connected = true

	if err := lobby.HandleEvent(EventTypeStart, nil, marcel); err != nil {
		t.Errorf("Couldn't start lobby: %s", err)
	}

	if lobby.Drawer() == nil {
		t.Error("Drawer should've been a, but was nil")
	}

	if lobby.Drawer() != marcel {
		t.Errorf("Drawer should've been a, but was %s", lobby.Drawer().Name)
	}

	lobby.Synchronized(func() {
		advanceLobby(lobby)
	})

	if lobby.Drawer() == nil {
		t.Error("Drawer should've been b, but was nil")
	}

	if lobby.Drawer() != kevin {
		t.Errorf("Drawer should've been b, but was %s", lobby.Drawer().Name)
	}

	lobby.Synchronized(func() {
		kickPlayer(lobby, kevin, 1)
	})

	if lobby.Drawer() == nil {
		t.Error("Drawer should've been c, but was nil")
	}

	if lobby.Drawer() != chantal {
		t.Errorf("Drawer should've been c, but was %s", lobby.Drawer().Name)
	}
}

func Test_lobby_calculateDrawerScore(t *testing.T) {
	t.Parallel()

	t.Run("only disconnected players, with score", func(t *testing.T) {
		t.Parallel()
		drawer := &Player{State: Drawing}
		lobby := Lobby{
			players: []*Player{
				drawer,
				{
					Connected:        false,
					LastScore:        100,
					lastUnbonusedGuesserScore: 100,
				},
				{
					Connected:        false,
					LastScore:        200,
					lastUnbonusedGuesserScore: 200,
				},
			},
			ScoreCalculation: ChillScoring,
		}

		require.Equal(t, 150, lobby.calculateDrawerScore())
	})
	t.Run("only disconnected players, with no score", func(t *testing.T) {
		t.Parallel()
		drawer := &Player{State: Drawing}
		lobby := Lobby{
			players: []*Player{
				drawer,
				{
					Connected:        false,
					LastScore:        0,
					lastUnbonusedGuesserScore: 0,
				},
				{
					Connected:        false,
					LastScore:        0,
					lastUnbonusedGuesserScore: 0,
				},
			},
			ScoreCalculation: ChillScoring,
		}

		require.Equal(t, 0, lobby.calculateDrawerScore())
	})
	t.Run("connected players, but no score", func(t *testing.T) {
		t.Parallel()
		drawer := &Player{State: Drawing}
		lobby := Lobby{
			players: []*Player{
				drawer,
				{
					Connected: true,
					LastScore: 0,
				},
				{
					Connected: true,
					LastScore: 0,
				},
			},
			ScoreCalculation: ChillScoring,
		}

		require.Equal(t, 0, lobby.calculateDrawerScore())
	})
	t.Run("connected players", func(t *testing.T) {
		t.Parallel()
		drawer := &Player{State: Drawing}
		lobby := Lobby{
			players: []*Player{
				drawer,
				{
					Connected:        true,
					LastScore:        110,
					lastUnbonusedGuesserScore: 100,
				},
				{
					Connected:        true,
					LastScore:        220,
					lastUnbonusedGuesserScore: 200,
				},
			},
			ScoreCalculation: ChillScoring,
		}

		require.Equal(t, 150, lobby.calculateDrawerScore())
	})
	t.Run("some connected players, some disconnected, some without score", func(t *testing.T) {
		t.Parallel()
		drawer := &Player{State: Drawing}
		lobby := Lobby{
			players: []*Player{
				drawer,
				{
					Connected:        true,
					LastScore:        100,
					lastUnbonusedGuesserScore: 100,
				},
				{
					Connected:        false,
					LastScore:        200,
					lastUnbonusedGuesserScore: 200,
				},
				{
					Connected:        true,
					LastScore:        0,
					lastUnbonusedGuesserScore: 0,
				},
				{
					Connected:        false,
					LastScore:        0,
					lastUnbonusedGuesserScore: 0,
				},
			},
			ScoreCalculation: ChillScoring,
		}

		require.Equal(t, 100, lobby.calculateDrawerScore())
	})
	t.Run("some connected players, some disconnected", func(t *testing.T) {
		t.Parallel()
		drawer := &Player{State: Drawing}
		lobby := Lobby{
			players: []*Player{
				drawer,
				{
					Connected:        true,
					LastScore:        100,
					lastUnbonusedGuesserScore: 100,
				},
				{
					Connected:        true,
					LastScore:        200,
					lastUnbonusedGuesserScore: 200,
				},
				{
					Connected:        false,
					LastScore:        300,
					lastUnbonusedGuesserScore: 300,
				},
				{
					Connected:        false,
					LastScore:        400,
					lastUnbonusedGuesserScore: 400,
				},
			},
			ScoreCalculation: ChillScoring,
		}

		require.Equal(t, 250, lobby.calculateDrawerScore())
	})
}

func Test_NoPrematureGameOver(t *testing.T) {
	t.Parallel()

	player, lobby, err := CreateLobby("", "test", "english", &EditableLobbySettings{
		Public:             false,
		DrawingTime:        120,
		Rounds:             4,
		MaxPlayers:         4,
		CustomWordsPerTurn: 3,
		ClientsPerIPLimit:  1,
		WordsPerTurn:       3,
	}, nil, ChillScoring)
	require.NoError(t, err)

	lobby.WriteObject = noOpWriteObject
	lobby.WritePreparedMessage = noOpWritePreparedMessage

	require.Equal(t, Unstarted, lobby.State)
	require.Equal(t, Standby, player.State)

	// The socket won't be called anyway, so its fine.
	player.ws = &gws.Conn{}
	player.Connected = true

	lobby.OnPlayerDisconnect(player)
	require.False(t, player.Connected)
	require.Equal(t, Standby, player.State)
	require.Equal(t, Unstarted, lobby.State)

	lobby.OnPlayerConnectUnsynchronized(player)
	require.True(t, player.Connected)
	require.Equal(t, Standby, player.State)
	require.Equal(t, Unstarted, lobby.State)
}
