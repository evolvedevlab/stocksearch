package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

const sep = ":"

var (
	inverted = make(map[string][]uint32)
	filters  = make(map[string][]uint32)
)

// for contracts, SymUnqName should 'STOCK EXP CE STK'
type Record struct {
	ExchangeCode   int     `json:"exchangecode"`
	ScripCode      int64   `json:"scripcode"`
	SymUnqName     string  `json:"symunqname"`
	InstrumentType *string `json:"instrumenttype"`
}

type Posting struct {
	ID           uint32
	Symunqname   string
	ScripCode    int64
	ExchangeCode uint8
}

func idxRank(inst *string) int {
	if inst != nil && *inst == "IDX" {
		return 0
	}
	return 1
}

func futRank(inst *string) int {
	if inst != nil && strings.HasPrefix(*inst, "FUT") {
		return 0
	}
	return 1
}

func cashRank(inst *string) int {
	if inst != nil {
		switch *inst {
		case "IDX":
			return 0
		case "EQ":
			return 1
		}
	}
	return 2
}

func main() {
	f, err := os.Open("master.json")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	var recs []Record
	if err := json.NewDecoder(f).Decode(&recs); err != nil {
		log.Fatal(err)
	}
	// sorts the data in order of priority (NSE, NFO, BSE, CDS, ...)
	slices.SortStableFunc(recs, func(a, b Record) int {
		if a.ExchangeCode != b.ExchangeCode {
			return a.ExchangeCode - b.ExchangeCode
		}
		switch a.ExchangeCode {
		case 0, 2:
			if r := cashRank(a.InstrumentType) - cashRank(b.InstrumentType); r != 0 {
				return r
			}
		case 1, 3, 5:
			if r := futRank(a.InstrumentType) - futRank(b.InstrumentType); r != 0 {
				return r
			}
		}
		return 0
	})

	fmt.Println("Indexing started")
	start := time.Now()
	postings := make(map[uint32]*Posting)
	var idx uint32
	for _, rec := range recs {
		var inst string
		if rec.InstrumentType != nil {
			inst = *rec.InstrumentType
		}

		tokens := tokenize(rec.SymUnqName)
		isIndex := inst == "IDX"
		p := &Posting{
			ID:           idx,
			ExchangeCode: uint8(rec.ExchangeCode),
			ScripCode:    rec.ScripCode,
			Symunqname:   rec.SymUnqName,
		}
		for _, t := range tokens {
			inverted[getValue("sym", t)] = append(inverted[getValue("sym", t)], p.ID)
			filters[getValue("exch", strconv.FormatUint(uint64(p.ExchangeCode), 10))] = append(filters[getValue("exch", strconv.FormatUint(uint64(p.ExchangeCode), 10))], p.ID)
			if isIndex {
				filters[getValue("idx", "true")] = append(filters[getValue("idx", "true")], p.ID)
			} else {
				filters[getValue("idx", "false")] = append(filters[getValue("idx", "false")], p.ID)
			}
		}
		postings[p.ID] = p
		idx++
	}
	recs = nil // no need

	for k, ids := range inverted {
		inverted[k] = slices.Clip(ids)
	}
	for k, ids := range filters {
		filters[k] = slices.Clip(ids)
	}

	fmt.Printf("Indexing of %d records took %dms\n", idx, time.Since(start).Milliseconds())

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		sym := r.URL.Query().Get("sym")
		idx := r.URL.Query().Get("idx")
		exch := r.URL.Query().Get("exch")
		fmap := make(map[string]string)
		if len(idx) > 0 {
			fmap["idx"] = idx
		}
		if len(exch) > 0 {
			fmap["exch"] = exch
		}

		sym, _ = url.QueryUnescape(sym)
		start := time.Now()
		hits, err := NewSearchQuery("sym"+sep+sym, 200, fmap)
		if err != nil {
			log.Fatal(err)
		}
		var out []*Posting
		for _, idx := range hits {
			out = append(out, postings[idx])
		}

		d := map[string]any{
			"took": strconv.FormatInt(time.Since(start).Microseconds(), 10) + "us",
			"data": out,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(d)
	})

	const addr = ":4000"
	log.Printf("Server running on addr %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}

func getValue(name, v string) string {
	return name + sep + v
}
