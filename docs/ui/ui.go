package ui

import (
	"time"

	"github.com/maxence-charriere/go-app/v10/pkg/app"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"onlinefuzzysearch/config"
	"onlinefuzzysearch/search"
)

// Render the full ui
func (h *searchComp) Render() app.UI {
	catholic := getCatholic()
	intTabs(h)
	initGrid()

	raw := "https://raw.githubusercontent.com/tintenfrass/simplechurchbookindexes/main/docs/"

	//Checkboxes
	cbs := make(map[int]map[string]app.HTMLDiv)
	for tab := 0; tab < tabs; tab++ {
		cbs[tab] = make(map[string]app.HTMLDiv)
		for _, place := range getPlacesList() {
			if !isValid(tab, place) {
				continue
			}

			pl := place //prevent Bug

			// Change checkbox state function
			changeValue := func(ctx app.Context, e app.Event) {
				h.checked[h.activeTab][pl] = !h.checked[h.activeTab][pl]
			}

			//Plus
			plus := func(ctx app.Context, e app.Event) {
				h.plusminus(true, pl)
			}
			//Minus
			minus := func(ctx app.Context, e app.Event) {
				h.plusminus(false, pl)
			}

			cb := app.Input().Type("checkbox").Checked(h.checked[tab][pl]).OnChange(changeValue).Attr("style", "float:left;")
			text := replace(pl)
			if _, exists := catholic[pl]; exists {
				cb = app.Input().Type("checkbox").Checked(h.checked[tab][pl]).OnChange(changeValue).Attr("style", "float:left;accent-color:darkred")
				text += " (kath)"
			}
			cbs[tab][pl] = app.Div().Body(
				app.Div().Style("float", "left").Body(
					app.Img().Src(raw+"plus.jpg").Style("display", "flex").Style("margin-top", "1px").OnClick(plus).Title("mehrfach Klicken um dieses Suchgebiet zu vergrößern"),
					app.Img().Src(raw+"minus.jpg").Style("display", "flex").Style("margin-top", "0px").OnClick(minus).Title("mehrfach Klicken um dieses Suchgebiet zu verkleiner"),
				),
				cb,
				app.Div().Style("float", "left").Body(
					app.Label().Text(text).OnClick(changeValue),
					app.Br(),
					app.Label().Text(search.GetMinMax(pl)).OnClick(changeValue).Attr("style", "color:dimgrey;font-size:7pt"),
				),
			)
		}
	}

	return app.Div().Body(
		app.Table().Body(
			app.Tr().Body(
				app.Td().Body(
					app.Div().Body(
						app.H2().Body(app.Text("Onlinesuche im Trauindex Sachsen")),
						app.Br(),
						app.Label().Text("Jahr Min "),
						app.Input().Type("range").Attr("min", config.YearMin).Attr("max", config.YearMax).OnChange(h.ValueTo(&h.slideValueMin)).Value(h.slideValueMin).Attr("style", "width: 600px"),
						app.Label().Text(h.slideValueMin),
						app.Br(),
						app.Label().Text("Jahr Max "),
						app.Input().Type("range").Attr("min", config.YearMin).Attr("max", config.YearMax).OnChange(h.ValueTo(&h.slideValueMax)).Value(h.slideValueMax).Attr("style", "width: 600px"),
						app.Label().Text(h.slideValueMax),
						app.Br(),
						app.Br(),
						app.Br(),
					),
				),
				app.Td().Body(
					app.Div().Style("margin-left", "60px").Body(
						app.Div().Style("font-weight", "bold").Body(app.Text("Suchalgorithmus:")).Title("Bestimmt wie genau die Suche ausgeführt wird, je nach Algorithmus können die Ergebnisse abweichen."),
						app.Br(),
						app.Div().Title("").Body(
							app.Input().Type("radio").Checked(true).OnChange(func(ctx app.Context, e app.Event) { h.algo = search.DamerauLevenshtein }).Name("algo"),
							app.Text("Damerau-Levenshtein"),
							app.Text(" ----> Ähnlichkeitssuche über kompletten Namen"),
						),
						app.Div().Title("Ergebnisse werden mit Soundex umgewandelt und diese dann mit Damerau-Levenshtein berechnet.").Body(
							app.Input().Type("radio").Checked(false).OnChange(func(ctx app.Context, e app.Event) { h.algo = search.SoundexDamerauLevenshtein }).Name("algo"),
							app.Text("Soundex + Damerau-Levenshtein"),
							app.Text(" ----> Phonetische Ähnlichkeitssuche, mehr Treffer, etwas langsamer"),
						),
						app.Div().Title("Der einzige Algorithmus ohne Ähnlichkeitssuche sondern klassisch nach einer festen Buchstabenkombination.").Body(
							app.Input().Type("radio").Checked(false).OnChange(func(ctx app.Context, e app.Event) { h.algo = search.Exact }).Name("algo"),
							app.Text("Klassisch"),
							app.Text(" ----> Buchstabengenau über Namensteile"),
						),
					),
				),
			),
		),
		createTabs(h, cbs),
		app.P().Body(
			app.Input().Type("text").Placeholder("Vorname").AutoFocus(true).OnChange(h.ValueTo(&h.searchValueV)).Attr("style", "width: 200px"),
			app.Input().Type("text").Placeholder("Nachname").AutoFocus(false).OnChange(h.ValueTo(&h.searchValueN)).Attr("style", "width: 150px"),
			app.Text(" "),
			app.Button().Text("Search").OnClick(h.search).Attr("style", "width: 100px"),
			app.Text(" "),
			app.Label().Text(h.debug),
		),
		app.Div().Body(h.results...),
		app.H3().Body().Text("Ortlise:"),
		app.A().Href("https://github.com/tintenfrass/simplechurchbookindexes/blob/main/stats.txt").Text("https://github.com/tintenfrass/simplechurchbookindexes/blob/main/stats.txt"),
		app.H3().Body().Text("Hinweise:"),
		app.Text("Die Suche erfolgt über den kompletten Vornamen und/oder Nachnamen des Bräutigams. Eine Suche über Namensteile (z.B: einzelne Vornamen) ist im Suchmodus Klassisch möglich, siehe Beispiele"),
		app.Br(),
		app.Text("Die Eingabefelder können auch leere gelassen werden, um damit nur nach Vor- oder nach Nachnamen zu suchen."),
		app.Br(),
		app.Text("Dabei wird eine Ähnlichkeitssuche benutzt und die Ergebnisse nach Treffergenauigkeit aufgelistet. (Ausnahme Suchmodus Klassisch)"),
		app.Br(),
		app.Text("Die Suche wird direkt im Browser ausgeführt, die Suchgeschwindigkeit ist damit stark abhängig vom Gerät womit diese Seite aufgerufen wird."),
		app.Br(),
		app.Text("Es wird Groß- und kleinschreibung unterschieden."),
		app.Br(),
		app.Text("Über die Reiter kann das Suchgebiet ausgewählt werden."),
		app.Br(),
		app.Br(),
		app.Text("Bsp: für die Suche:"),
		app.Br(),
		app.B().Text("Max Moritz | Mustermann"),
		app.Text(" => bei mehreren Vornahmen ist die Reihenfolge wichtig. Hat diese Person im Index aber noch weitere Vornamen oder in anderer Reihenfolge, dann wird sie in den top Ergebnissen wahrscheinlich nicht gefunden."),
		app.Br(),
		app.B().Text("(leer) | Schönberg"),
		app.Text(" => Sucht nach Nachname Schönberg mit beliebigen Vornamen. (Adelige Nachnamen z.B. 'von Schönberg' sind im Index ebenfalls oft als 'Schönberg' geführt und können (außer in Torgau-Delitzsch und Auerbach) nicht von der nicht-adeligen Variante unterschieden werden)"),
		app.Br(),
		app.Br(),
		app.Text("Im Suchmodus "), app.B().Text("Klassisch"), app.Text(" wird buchstabengenau gesucht, nur damit kann gezielt nach Namensbestandteilen gesucht werden. Dabei muss aber beachtet werden, dass viele Namen mehrere Schreibweisen haben. Bsp:"),
		app.Br(),
		app.B().Text("Napoleon | (leer)"),
		app.Text(" => Liefert Ergebnisse wo in den Vornamen das Wort 'Napoleon' enthalten ist, egal ob es weitere Vornamen davor oder danach gibt."),
		app.Br(),
		app.B().Text("lieb | Qu"),
		app.Text(" => Liefert Ergebnisse, wo im Vornamen 'lieb' und im Nachnamen 'Qu' enthalten ist"),
		app.Br(),
		app.Br(),
		app.Text("Weitere Informationen zu den Suchalgorithmen:"),
		app.Br(),
		app.A().Href("https://de.wikipedia.org/wiki/Levenshtein-Distanz").Text(" (Damerau-)Levenshtein-Distanz"),
		app.Br(),
		app.A().Href("https://srinivas-kulkarni.medium.com/jaro-winkler-vs-levenshtein-distance-2eab21832fd6").Text(" Jaro-Winkler vs. Levenshtein"),
		app.Br(),
		app.A().Href("https://de.wikipedia.org/wiki/K%C3%B6lner_Phonetik").Text(" Soundex (Kölner Phonetik)"),
		app.Br(),
		app.Br(),
		app.Text("Ergebnisse:"),
		app.Br(),
		app.Text("In den Ergebnissen führt der erste Link zur Datei mit den Roh-Daten, das kann helfen die genaue Position des Eintrages im Kirchenbuch zu finden."),
		app.Br(),
		app.Text("Manche Kirchenbücher sind auch nicht chronologisch bzw. die Daten im Buch verstreut."),
		app.Br(),
		app.Text("Es gibt auch immer mal wieder Fehler in den Daten, falsch erfasste Namen oder manchmal ist das Jahr um 1 verrutscht, etc."),
		app.Br(),
		app.Br(),
		app.Text("Der zweite Link führt direkt zum Kirchenbuch, meistens auch auf den richtigen Scan, das kann durch Fehler aber evtl. auch etwas abweichen."),
		app.Br(),
		app.Text("Die Archion-Links bringen nur was, wenn man bei Archion einen Pass hat."),
		app.Br(),
		app.Br(),
		app.Text("Die Kirchengemeinden sind grob geographisch angeordnet, siehe auch: "),
		app.A().Href("https://www.google.com/maps/d/viewer?mid=1FYfIGUV4g66wImeIqkkr8lcs8kzaAx4s&ll=50.96592383350824%2C13.63222561152344&z=10").Text("Karte Kirchenbücher Sachsen"),
		app.Br(),
		app.Br(),
		app.H3().Body().Text("Mehr Informationen zum Projekt:"),
		app.A().Href("https://github.com/tintenfrass/simplechurchbookindexes").Text("https://github.com/tintenfrass/simplechurchbookindexes"),
		app.Br(),
		app.Br(),
		app.H3().Body().Text(" v1.13 (Dezember 2026) latest updates:"),
		app.Label().Text("Trauungen aus dem Gebiet Delitzsch hinzugefügt"),
		app.Br(),
		app.Label().Text("Default ist der Tab Sachsen nun vorausgewählt"),
		app.Br(),
		app.Label().Text("Ortsliste ergänzt"),
		app.Br(),
		app.Label().Text("kleine Fehlerkorrekturen"),
	).Attr("style", "font-family:verdana,sans-serif;font-size:8pt")
}

// after rendering
func (h *searchComp) OnMount(ctx app.Context) {
	start := time.Now()
	search.LoadData()

	//set defaults, slider and checkboxes
	h.slideValueMin = config.YearMin
	h.slideValueMax = config.YearMax
	h.activeTab = defaultTab

	// activate all checkboxes
	h.checked = make(map[int]map[string]bool)
	for tab := 0; tab < tabs; tab++ {
		h.checked[tab] = make(map[string]bool)
		for _, place := range getPlacesList() {
			if !isValid(tab, place) {
				continue
			}
			h.checked[tab][place] = true
		}
	}

	count := 0
	for _, value := range search.Data.Marriages {
		count += len(value.Data)
	}

	_ = time.Since(start) //debug only

	p := message.NewPrinter(language.German)
	h.debug = p.Sprintf("%d Datensätze geladen", count)
}
