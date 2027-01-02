package golfer

import (
	"database/sql"
	"errors"

	"github.com/code-golf/code-golf/config"
	"github.com/code-golf/code-golf/uuid"
	"github.com/vinovest/sqlx"
)

// Get a Golfer given a session ID, updates the session's last used time.
func Get(db *sqlx.DB, sessionID uuid.UUID, userAgent string) *Golfer {
	var golfer Golfer

	if err := db.Get(
		&golfer,
		`WITH golfer AS (
		    UPDATE sessions
		       SET browser = $4, last_used = DEFAULT
		     WHERE id = $1
		 RETURNING user_id
		), failing AS (
		    SELECT hole, lang
		      FROM solutions
		      JOIN golfer USING(user_id)
		     WHERE failing
		  GROUP BY hole, lang
		  ORDER BY hole, lang
		)  SELECT u.about                                   about,
		          u.admin                                   admin,
		          u.avatar_url                              avatar_url,
		          COALESCE(bytes.points, 0)                 bytes_points,
		          COALESCE(chars.points, 0)                 chars_points,
		          u.country                                 country,
		          u.delete                                  delete,
		          u.id                                      id,
		          u.name                                    name,
		          u.pronouns                                pronouns,
		          COALESCE(r.name, '')                      referrer,
		          u.settings                                settings,
		          u.show_country                            show_country,
		          w.week IS NOT NULL                        solved_hole_of_the_week,
		          u.sponsor                                 sponsor,
		          u.started                                 started,
		          u.theme                                   theme,
		          u.time_zone                               time_zone,
		          u.uses_ai                                 uses_ai,
		          ARRAY(SELECT cheevo
		                  FROM cheevos
		                 WHERE user_id = u.id
		              ORDER BY cheevo)                      cheevos,
		          (SELECT COALESCE(json_agg(failing), '[]')
		             FROM failing)                          failing_solutions,
		          ARRAY(SELECT followee_id
		                  FROM follows
		                 WHERE follower_id = u.id
		              ORDER BY followee_id)                 following,
		          (SELECT COUNT(*)
		             FROM notes WHERE user_id = u.id) > 0   has_notes,
		          ARRAY(SELECT target_id
		                  FROM hides
		                 WHERE golfer_id = u.id
		              ORDER BY target_id)                   hiding,
		          EXISTS(SELECT *
		                   FROM solutions
		                  WHERE user_id = u.id
		                    AND hole = ANY($2))             solved_latest_hole,
		          EXISTS(SELECT *
		                   FROM solutions
		                  WHERE user_id = u.id
		                    AND lang = $3)                  solved_latest_lang
		     FROM golfers_with_avatars u
		     JOIN golfer g        ON u.id = g.user_id
		LEFT JOIN users  r        ON r.id = u.referrer_id
		LEFT JOIN points bytes    ON u.id = bytes.user_id AND bytes.scoring = 'bytes'
		LEFT JOIN points chars    ON u.id = chars.user_id AND chars.scoring = 'chars'
		LEFT JOIN weekly_solves w ON u.id = w.user_id AND w.week = this_week()`,
		sessionID,
		config.LatestHoles,
		config.LatestLang,
		userAgent,
	); errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		panic(err)
	}

	// Migrate legacy config key.
	if _, ok := golfer.Settings["hole"]["multi-window-layout"]; ok {
		golfer.Settings["hole"]["layout"] = "tabs"
		delete(golfer.Settings["hole"], "multi-window-layout")
	}

	return &golfer
}

func GetInfo(db *sqlx.DB, name string) *GolferInfo {
	info := GolferInfo{
		CheevosTotal: len(config.CheevoList),
		HolesTotal:   len(config.HoleList),
		LangsTotal:   len(config.LangList),
	}

	if err := db.Get(
		&info,
		`WITH medals AS (
		   SELECT user_id,
		          COUNT(*) FILTER (WHERE medal = 'unicorn') unicorn,
		          COUNT(*) FILTER (WHERE medal = 'diamond') diamond,
		          COUNT(*) FILTER (WHERE medal = 'gold'   ) gold,
		          COUNT(*) FILTER (WHERE medal = 'silver' ) silver,
		          COUNT(*) FILTER (WHERE medal = 'bronze' ) bronze
		     FROM medals
		     JOIN users ON users.id = user_id
		    WHERE medals.uses_ai = users.uses_ai
		 GROUP BY user_id
		)  SELECT about,
		          admin,
		          avatar_url,
		          COALESCE(bronze, 0)                   bronze,
		          ARRAY(
		            SELECT cheevo
		              FROM cheevos
		             WHERE user_id = golfers_with_avatars.id
		          ORDER BY cheevo
		          )                                     cheevos,
		          country_flag                          country_flag,
		          COALESCE(diamond, 0)                  diamond,
		          COALESCE(gold, 0)                     gold,
		          (SELECT COUNT(DISTINCT hole)
		             FROM stable_passing_solutions
		            WHERE user_id = id)                 holes,
		          id,
		          (SELECT COUNT(DISTINCT lang)
		             FROM stable_passing_solutions
		            WHERE user_id = id)                 langs,
		          name                                  name,
		          COALESCE(bytes.points, 0)             bytes_points,
		          COALESCE(chars.points, 0)             chars_points,
		          pronouns                              pronouns,
		          COALESCE(silver, 0)                   silver,
		          sponsor,
		          started,
		          COALESCE(unicorn, 0)                  unicorn,
		          uses_ai,
		          uuid
		     FROM golfers_with_avatars
		LEFT JOIN medals       ON id = medals.user_id
		LEFT JOIN points bytes ON id = bytes.user_id AND bytes.scoring = 'bytes'
		LEFT JOIN points chars ON id = chars.user_id AND chars.scoring = 'chars'
		    WHERE name = $1`,
		name,
	); errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		panic(err)
	}

	info.HolesAuthored = config.HolesByAuthor[info.UUID]

	if err := db.Select(
		&info.Referrals,
		` SELECT avatar_url, name
		    FROM golfers_with_avatars
		   WHERE referrer_id = $1
		ORDER BY name`,
		info.ID,
	); err != nil {
		panic(err)
	}

	return &info
}
