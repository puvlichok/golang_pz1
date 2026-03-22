package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

// FuelData — нова назва для FuelComposition
type FuelData struct {
	H, C, S, N, O, W, A, Q float64
}

type OilData struct {
	C, H, O, S, V, W, A, Qdaf float64
}

// Використовуємо методи структур для розрахунків
func (f FuelData) GetMetrics() (dry FuelData, comb FuelData, qp, qd, qdaf, k1, k2 float64) {
	k1 = 100 / (100 - f.W)
	k2 = 100 / (100 - f.W - f.A)

	dry = FuelData{
		H: f.H * k1, C: f.C * k1, S: f.S * k1,
		N: f.N * k1, O: f.O * k1, A: f.A * k1,
	}

	comb = FuelData{
		H: f.H * k2, C: f.C * k2, S: f.S * k2,
		N: f.N * k2, O: f.O * k2,
	}

	qp = (339*f.C + 1030*f.H - 108.8*(f.O-f.S) - 25*f.W) / 1000
	qd = qp * k1
	qdaf = qp * k2
	return
}

func (o OilData) CalcWorkMass() (OilData, float64) {
	ratio := (100 - o.W - o.A) / 100
	result := OilData{
		C: o.C * ratio, H: o.H * ratio, O: o.O * ratio,
		S: o.S * ratio, V: o.V * ratio, W: o.W, A: o.A,
	}
	heat := o.Qdaf*(100-o.W-o.A)/100 - 0.025*o.W
	return result, heat
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	render(w, r, "templates/temp.html", func(r *http.Request) interface{} {
		var f FuelData
		f.H, _ = strconv.ParseFloat(r.FormValue("H"), 64)
		f.C, _ = strconv.ParseFloat(r.FormValue("C"), 64)
		f.S, _ = strconv.ParseFloat(r.FormValue("S"), 64)
		f.N, _ = strconv.ParseFloat(r.FormValue("N"), 64)
		f.O, _ = strconv.ParseFloat(r.FormValue("O"), 64)
		f.W, _ = strconv.ParseFloat(r.FormValue("W"), 64)
		f.A, _ = strconv.ParseFloat(r.FormValue("A"), 64)

		d, c, qp, qd, qdaf, k1, k2 := f.GetMetrics()
		return struct {
			In                   FuelData
			Dry                  FuelData
			Comb                 FuelData
			Qp, Qd, Qdaf, K1, K2 float64
		}{f, d, c, qp, qd, qdaf, k1, k2}
	})
}

func oilHandler(w http.ResponseWriter, r *http.Request) {
	render(w, r, "templates/mob.html", func(r *http.Request) interface{} {
		var o OilData
		o.C, _ = strconv.ParseFloat(r.FormValue("C"), 64)
		o.H, _ = strconv.ParseFloat(r.FormValue("H"), 64)
		o.O, _ = strconv.ParseFloat(r.FormValue("O"), 64)
		o.S, _ = strconv.ParseFloat(r.FormValue("S"), 64)
		o.V, _ = strconv.ParseFloat(r.FormValue("V"), 64)
		o.W, _ = strconv.ParseFloat(r.FormValue("W"), 64)
		o.A, _ = strconv.ParseFloat(r.FormValue("A"), 64)
		o.Qdaf, _ = strconv.ParseFloat(r.FormValue("Qdaf"), 64)

		res, heat := o.CalcWorkMass()
		return struct {
			In   OilData
			Out  OilData
			Heat float64
		}{o, res, heat}
	})
}

// Допоміжна функція для рендеру, щоб не дублювати код
func render(w http.ResponseWriter, r *http.Request, path string, logic func(*http.Request) interface{}) {
	tmpl := template.Must(template.ParseFiles(path))
	if r.Method == http.MethodPost {
		tmpl.Execute(w, logic(r))
	} else {
		tmpl.Execute(w, nil)
	}
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", mainHandler)
	http.HandleFunc("/mazut", oilHandler)
	fmt.Println("App started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
