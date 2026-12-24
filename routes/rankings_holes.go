package routes

import (
	"net/http"
	"strings"
	"time"

	"github.com/code-golf/code-golf/config"
	"github.com/code-golf/code-golf/golfer"
	"github.com/code-golf/code-golf/pager"
	"github.com/code-golf/code-golf/session"
)

// GET /rankings/holes/{hole}/{lang}/{scoring}
func rankingsHolesGET(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Distribution []struct {
			Frequency int  `json:"frequency"`
			Me        bool `json:"me"`
			Strokes   int  `json:"strokes"`
		}
		AI                                    string
		Hole, PrevHole, NextHole              *config.Hole
		HoleID, LangID, OtherScoring, Scoring string
		Pager                                 *pager.Pager
		Rows                                  []struct {
			golfer.GolferLink

			Holes, Points, Rank, Row, Strokes, Total int
			Lang                                     *config.Lang
			OtherStrokes                             *int
			Submitted                                time.Time
			Time                                     time.Duration
		}
	}{
		AI:      r.URL.Query().Get("ai"),
		HoleID:  param(r, "hole"),
		LangID:  param(r, "lang"),
		Pager:   pager.New(r),
		Scoring: param(r, "scoring"),
	}

	// aiFilter is nil for "Both", true for "AI Only", false for "Human Only".
	var aiFilter *bool

	switch data.AI {
	case "":
		data.AI = "all"
	case "human":
		f := false
		aiFilter = &f
	case "ai":
		t := true
		aiFilter = &t
	case "all":
	default:
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if data.HoleID != "all" && config.AllHoleByID[data.HoleID] == nil ||
		data.LangID != "all" && config.AllLangByID[data.LangID] == nil ||
		data.Scoring != "chars" && data.Scoring != "bytes" {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if data.Hole = config.AllHoleByID[data.HoleID]; data.Hole != nil {
		data.PrevHole, data.NextHole = getPrevNextHole(r, data.Hole)
	}

	if data.Scoring == "bytes" {
		data.OtherScoring = "chars"
	} else {
		data.OtherScoring = "bytes"
	}

	var sql string
	var bind []any

	if data.HoleID == "all" && data.LangID == "all" {
		sql = `SELECT avatar_url                                  avatar_url,
			         country_flag                                country_flag,
			         holes                                       holes,
			         name                                        name,
			         points                                      points,
			         RANK() OVER (ORDER BY points DESC, strokes) rank,
			         strokes                                     strokes,
			         submitted                                   submitted,
			         COUNT(*) OVER()                             total
			    FROM points
			    JOIN golfers_with_avatars ON user_id = id
			   WHERE scoring = $1
			     AND ($4::bool IS NULL OR uses_ai = $4)
			ORDER BY rank, submitted
			   LIMIT $2 OFFSET $3`

		bind = []any{data.Scoring, pager.PerPage, data.Pager.Offset, aiFilter}
	} else if data.HoleID == "all" {
		sql = `WITH summed AS (
			    SELECT user_id,
			           COUNT(*)             holes,
			           SUM(points_for_lang) points,
			           SUM(strokes)         strokes,
			           MAX(submitted)       submitted
			      FROM rankings
			     WHERE lang    = $1
			       AND scoring = $2
			       AND NOT experimental_hole
			  GROUP BY user_id
			) SELECT avatar_url                                   avatar_url,
			         country_flag                                 country_flag,
			         holes                                        holes,
			         name                                         name,
			         points                                       points,
			         RANK() OVER (
			           ORDER BY points DESC, holes DESC, strokes) rank,
			         strokes                                      strokes,
			         submitted                                    submitted,
			         COUNT(*) OVER()                              total
			    FROM summed
			    JOIN golfers_with_avatars ON user_id = id
			   WHERE ($5::bool IS NULL OR uses_ai = $5)
			ORDER BY rank, submitted
			   LIMIT $3 OFFSET $4`

		bind = []any{
			data.LangID, data.Scoring, pager.PerPage, data.Pager.Offset, aiFilter,
		}
	} else if data.LangID == "all" {
		rankCol := "rank_overall"
		if aiFilter != nil {
			rankCol = "RANK() OVER (ORDER BY rank_overall)"
		}

		sql = `SELECT avatar_url       avatar_url,
			          country_flag     country_flag,
			          lang             lang,
			          name             name,
			          other_strokes    other_strokes,
			          points           points,
			          ` + rankCol + `  rank,
			          row_overall      row,
			          strokes          strokes,
			          submitted        submitted,
			          time_ms * 1e6    time,
			          COUNT(*) OVER()  total
			     FROM rankings
			     JOIN golfers_with_avatars ON user_id = id
			    WHERE hole = $1 AND scoring = $2
			      AND ($5::bool IS NULL OR uses_ai = $5)
			 ORDER BY rank_overall, submitted
			    LIMIT $3 OFFSET $4`

		bind = []any{
			data.HoleID, data.Scoring, pager.PerPage, data.Pager.Offset, aiFilter,
		}
	} else {
		rankCol := "rankings.rank"
		if aiFilter != nil {
			rankCol = "RANK() OVER (ORDER BY rankings.rank)"
		}

		sql = `SELECT avatar_url       avatar_url,
			          country_flag     country_flag,
			          lang             lang,
			          name             name,
			          other_strokes    other_strokes,
			          points_for_lang  points,
			          ` + rankCol + `  rank,
			          row              row,
			          strokes          strokes,
			          submitted        submitted,
			          time_ms * 1e6    time,
			          COUNT(*) OVER()  total
			     FROM rankings
			     JOIN golfers_with_avatars ON user_id = id
			    WHERE hole = $1 AND lang = $2 AND scoring = $3
			      AND ($6::bool IS NULL OR uses_ai = $6)
			 ORDER BY rankings.rank, submitted
			    LIMIT $4 OFFSET $5`

		bind = []any{
			data.HoleID, data.LangID, data.Scoring, pager.PerPage,
			data.Pager.Offset, aiFilter,
		}
	}

	if err := session.Database(r).Select(&data.Rows, sql, bind...); err != nil {
		panic(err)
	}

	if len(data.Rows) > 0 {
		data.Pager.Total = data.Rows[0].Total
	}

	if data.LangID != "all" && data.HoleID != "all" {
		if err := session.Database(r).Select(
			&data.Distribution,
			` SELECT strokes                                  strokes,
			         COUNT(*)                                 frequency,
			         COUNT(*) FILTER (WHERE user_id = $4) > 0 me
			    FROM rankings
			   WHERE hole = $1 AND lang = $2 AND scoring = $3
			GROUP BY strokes
			ORDER BY strokes`,
			data.HoleID, data.LangID, data.Scoring, session.Golfer(r),
		); err != nil {
			panic(err)
		}
	}

	if data.Pager.Calculate() {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	var desc strings.Builder
	if data.Hole != nil {
		desc.WriteString(data.Hole.Name)
		desc.WriteString(" in ")
	} else {
		desc.WriteString("All holes in ")
	}

	if lang, ok := config.AllLangByID[data.LangID]; ok {
		desc.WriteString(lang.Name)
		desc.WriteString(" in ")
	} else {
		desc.WriteString("all languages in ")
	}

	desc.WriteString(data.Scoring)
	desc.WriteByte('.')

	render(w, r, "rankings/holes", data, "Rankings: Holes", desc.String())
}
