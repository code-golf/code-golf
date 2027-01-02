CREATE EXTENSION citext;

CREATE TYPE cheevo AS ENUM (
    '0xdead', '4×4', '8-bit-wonder', 'aged-like-fine-wine', 'alchemist',
    'alphabet-soup', 'archivist', 'assembly-required', 'bakers-dozen',
    'big-brother', 'biohazard', 'bird-is-the-word', 'black-box-testing',
    'blackjack', 'bullseye', 'busy-beaver', 'caffeinated', 'card-sharp',
    'catch-of-the-week', 'centenarian', 'cobowl', 'count-to-ten',
    'cunning-linguist', 'dammit-janet', 'different-strokes',
    'disappearing-act', 'dont-panic', 'double-slit-experiment',
    'down-to-the-metal', 'early-bird-catches-the-worm', 'eight-days-a-week',
    'elephpant-in-the-room', 'emergency-room', 'evil-scheme', 'finely-structured',
    'fish-n-chips', 'five', 'flag-those-mines', 'fore', 'forty-winks',
    'full-stack-dev', 'go-forth', 'going-postal', 'gone-in-60-holes',
    'happy-birthday-code-golf', 'happy-go-lucky', 'hello-world',
    'hextreme-agony', 'hold-the-fortnight', 'horse-of-a-different-color',
    'how-about-second-pi', 'hugs-and-kisses', 'inception', 'independence-day',
    'interview-ready', 'into-space', 'its-over-9000', 'jeweler',
    'just-kidding', 'like-comment-subscribe', 'marathon-runner',
    'mary-had-a-little-lambda', 'may-the-4ᵗʰ-be-with-you',
    'my-god-its-full-of-stars', 'neunundneunzig-luftballons',
    'never-eat-shredded-wheat', 'no-man-is-an-island', 'off-the-grid',
    'omniglot', 'omniglutton', 'once-in-a-blue-moon', 'ouroboros',
    'out-of-spec', 'overflowing', 'pangramglot', 'patches-welcome',
    'phileas-fogg', 'pi-day', 'piña-colada', 'polyglot', 'polyglutton',
    'prime-time', 'ramanujans-lost-notebook', 'real-programmers', 'right-on',
    'ring-toss', 'rm-rf', 'rtfm', 'rule-34', 's-box-360', 'script-kiddie',
    'shout', 'simon-sed', 'sinosphere', 'slowcoach', 'smörgåsbord',
    'solve-quine', 'sounds-quite-nice', 'takeout', 'texnical-know-how',
    'the-pen-is-mightier', 'the-secret-of-nim', 'the-watering-hole',
    'tim-toady', 'tl-dr', 'turn-over-a-new-leaf', 'twelvetide',
    'twenty-kiloleagues', 'typesetter', 'under-pressure', 'up-to-eleven',
    'vampire-byte', 'watt-are-you-doing', 'when-in-rome', 'x-factor', 'x86',
    'zoodiac-signs'
);

CREATE TYPE connection AS ENUM (
    'discord', 'github', 'gitlab', 'gravatar', 'stack-overflow'
);

CREATE TYPE hole AS ENUM (
    '12-days-of-christmas', '24-game', '99-bottles-of-beer',
    'abundant-numbers', 'abundant-numbers-long', 'alphabetic-numbers',
    'apérys-constant', 'arabic-to-roman', 'arithmetic-numbers', 'arrows',
    'ascending-primes', 'ascii-table', 'billiards', 'binary-lambda-calculus',
    'blackjack-dealer', 'box-plot', 'brainfuck', 'calendar',
    'card-number-validation', 'catalan-numbers', 'catalans-constant',
    'chess960-decoder', 'chess960-encoder', 'chess-move-validation',
    'christmas-trees', 'collatz', 'connect-four', 'continued-fractions',
    'crossword', 'css-colors', 'css-colors-inverse', 'css-grid', 'cubes',
    'day-of-week', 'deviccis-tesseract-constant', 'dfa-simulator',
    'diamonds', 'divisors', 'dragon-curve',
    'ellipse-perimeters', 'emirp-numbers', 'emirp-numbers-long', 'emojify',
    'evil-numbers', 'evil-numbers-long', 'factorial-factorisation',
    'farey-sequence', 'fibonacci', 'fizz-buzz', 'flags',
    'floyd-steinberg-dithering', 'foo-fizz-buzz-bar',
    'forsyth-edwards-notation', 'fractions', 'game-of-life',
    'gijswijts-sequence', 'gps-satellite-identification', 'gray-code-decoder',
    'gray-code-encoder', 'happy-numbers', 'happy-numbers-long',
    'hexagonal-spiral', 'hexdump', 'highly-composite-numbers',
    'hilbert-curve', 'huffman-encoder', 'intersection', 'inventory-sequence',
    'isbn', 'jacobi-symbol', 'kaprekar-numbers', 'kolakoski-constant',
    'kolakoski-sequence', 'langtons-ant', 'leap-years',
    'levenshtein-distance', 'leyland-numbers', 'ln-2', 'look-and-say',
    'lucky-numbers', 'lucky-tickets', 'lyndon-factorization', 'mahjong',
    'mandelbrot', 'maze', 'medal-tally', 'minesweeper', 'morse-decoder',
    'morse-encoder', 'multitap-input', 'musical-chords', 'n-queens',
    'narcissistic-numbers', 'nfa-simulator', 'nim', 'niven-numbers',
    'niven-numbers-long', 'number-spiral', 'numbrix', 'odd-polyomino-tiling',
    'odious-numbers', 'odious-numbers-long', 'ordinal-numbers',
    'p-adic-expansion', 'palindromemordnilap', 'pangram-grep',
    'partition-numbers', 'pascals-triangle', 'pernicious-numbers',
    'pernicious-numbers-long', 'poker', 'polygon-triangulations',
    'polyominoes', 'prime-numbers', 'prime-numbers-long', 'proximity-grid',
    'qr-decoder', 'qr-encoder', 'quadratic-formula', 'quine', 'recamán',
    'rectangle-fill', 'repeating-decimals', 'reverse-polish-notation',
    'reversi', 'rijndael-s-box', 'rock-paper-scissors-spock-lizard',
    'roman-to-arabic', 'rot13', 'rule-110', 'scrambled-sort',
    'semiprime-numbers', 'set', 'seven-segment', 'si-units',
    'sierpiński-triangle', 'significant-figures', 'smith-numbers',
    'smooth-numbers', 'snake', 'spelling-numbers', 'sphenic-numbers',
    'star-battle', 'star-wars-gpt', 'star-wars-opening-crawl', 'sudoku',
    'sudoku-fill-in', 'suit-up', 'taxicab-numbers', 'ten-pin-bowling',
    'thue-morse-constant', 'tic-tac-toe', 'time-distance', 'tongue-twisters',
    'topological-sort', 'tower-of-hanoi', 'transpose-sentence',
    'triangular-numbers', 'trinomial-triangle', 'turtle', 'tutorial',
    'ulam-sequence', 'united-states', 'vampire-numbers', 'van-eck-sequence',
    'whitespace', 'yellowstone-permutation', 'zeckendorf-representation',
    'zodiac-signs', 'γ', 'λ', 'π', 'τ', 'φ', '√2', '𝑒'
);

-- FIXME Not wild about these being titlecase, all other enums are lowercase.
CREATE TYPE hole_category AS ENUM (
    'Art', 'Computing', 'Gaming', 'Mathematics', 'Sequence', 'Transform'
);

CREATE TYPE idea_category AS ENUM ('cheevo', 'hole', 'lang', 'other');

CREATE TYPE lang AS ENUM (
    '05ab1e', 'algol-68', 'apl', 'arkscript', 'arturo', 'assembly', 'awk',
    'bash', 'basic', 'befunge', 'berry', 'bqn', 'brainfuck', 'c', 'c-sharp',
    'civet', 'cjam', 'clojure', 'cobol', 'coconut', 'coffeescript',
    'common-lisp', 'cpp', 'crystal', 'd', 'dart', 'egel', 'elixir', 'erlang',
    'f-sharp', 'factor', 'fennel', 'fish', 'forth', 'fortran', 'gleam', 'go',
    'golfscript', 'groovy', 'harbour', 'hare', 'haskell', 'haxe', 'hexagony',
    'hush', 'hy', 'iogii', 'j', 'janet', 'java', 'javascript', 'jq', 'julia',
    'k', 'knight', 'kotlin', 'lean', 'lily', 'lua', 'luau', 'nim', 'ocaml',
    'odin', 'pascal', 'perl', 'php', 'picat', 'powershell', 'prolog',
    'python', 'qore', 'r', 'racket', 'raku', 'rebol', 'rexx', 'rockstar',
    'ruby', 'rust', 'scala', 'scheme', 'sed', 'sql', 'squirrel', 'stax',
    'swift', 'tcl', 'tex', 'uiua', 'umka', 'v', 'vala', 'viml', 'vyxal',
    'wren', 'zig', 'zuzuscript'
);

CREATE TYPE medal AS ENUM ('unicorn', 'diamond', 'gold', 'silver', 'bronze');

CREATE TYPE pronouns AS ENUM ('he/him', 'he/they', 'she/her', 'she/they', 'they/them');

CREATE TYPE scoring AS ENUM ('bytes', 'chars');

CREATE TYPE theme AS ENUM ('auto', 'dark', 'light');

CREATE TABLE discord_records (
    hole    hole NOT NULL,
    lang    lang NOT NULL,
    message text NOT NULL,
    channel text NOT NULL,
    PRIMARY KEY (hole, lang)
);

CREATE TABLE discord_state (
    key   text NOT NULL PRIMARY KEY,
    value text NOT NULL
);

CREATE UNLOGGED TABLE ideas (
    id          int           NOT NULL PRIMARY KEY,
    thumbs_down int           NOT NULL,
    thumbs_up   int           NOT NULL,
    title       text          NOT NULL UNIQUE,
    category    idea_category NOT NULL DEFAULT 'other'
);

CREATE TABLE users (
    id           int       NOT NULL PRIMARY KEY,
    admin        bool      NOT NULL DEFAULT false,
    sponsor      bool      NOT NULL DEFAULT false,
    name         citext    NOT NULL UNIQUE,
    time_zone    text,
    delete       timestamp,
    country      char(2),
    show_country bool      NOT NULL DEFAULT false,
    referrer_id  int                REFERENCES users(id) ON DELETE SET NULL,
    theme        theme     NOT NULL DEFAULT 'auto',
    pronouns     pronouns,
    settings     jsonb     NOT NULL DEFAULT '{}'::jsonb,
    about        text      NOT NULL DEFAULT '',
    country_flag char(2)            GENERATED ALWAYS AS
        (CASE WHEN show_country THEN country END),
    uuid         uuid      NOT NULL UNIQUE DEFAULT uuidv7(),
    started      timestamp NOT NULL GENERATED ALWAYS AS
        (timezone('UTC', uuid_extract_timestamp(uuid))),
    uses_ai      bool      NOT NULL DEFAULT true,
    CHECK (country IS NULL OR country ~ '^[A-Z]{2}$'),
    CHECK (id != referrer_id),             -- Can't refer yourself!
    CHECK (name ~ '^[A-Za-z0-9_-]{1,42}$') -- 1 - 42 ASCII word/hyphen chars.
);

CREATE TABLE cheevos (
    earned  timestamp NOT NULL DEFAULT TIMEZONE('UTC', NOW()),
    user_id int       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    cheevo  cheevo    NOT NULL,
    PRIMARY KEY (user_id, cheevo)
);

CREATE TABLE connections (
    id            bigint     NOT NULL,
    connection    connection NOT NULL,
    user_id       int        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    discriminator smallint,
    public        bool       NOT NULL DEFAULT false,
    username      text       NOT NULL,
    avatar_url    text,
    PRIMARY KEY (connection, id),
    UNIQUE (connection, user_id)
);

CREATE TABLE follows (
    follower_id int       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    followee_id int       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    followed    timestamp NOT NULL DEFAULT TIMEZONE('UTC', NOW()),
    PRIMARY KEY (follower_id, followee_id),
    CHECK (follower_id != followee_id)  -- Can't follow yourself!
);

CREATE TABLE hides (
    golfer_id int       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    target_id int       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    hidden    timestamp NOT NULL DEFAULT TIMEZONE('UTC', NOW()),
    PRIMARY KEY (golfer_id, target_id),
    CHECK (golfer_id != target_id)  -- Can't hide yourself!
);

-- TODO This eventually needs to not hardcode github in order to allow log in
--      with other providers, we'll probably have a "primary connection" col
--      on users (which also needs to be renamed to golfers one day).
--      See https://dba.stackexchange.com/questions/112061
CREATE VIEW golfers_with_avatars AS
     SELECT u.*, COALESCE(avatar_url, '/icon-fill.svg') avatar_url
       FROM users       u
       JOIN connections c ON c.user_id = u.id AND c.connection = 'github';

-- config/data/holes.toml is the canonical source of truth for hole data.
-- This table is a shadow copy, updated on startup, used in DB queries.
CREATE UNLOGGED TABLE holes (
    id         hole          NOT NULL PRIMARY KEY,
    experiment int           NOT NULL,
    name       citext        NOT NULL,
    category   hole_category NOT NULL
);

-- Ditto for config/data/langs.toml.
CREATE UNLOGGED TABLE langs (
    id           lang   NOT NULL PRIMARY KEY,
    experiment   int    NOT NULL,
    digest_trunc bytea  NOT NULL,
    name         citext NOT NULL
);

CREATE TABLE notes (
    user_id int  NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    hole    hole NOT NULL,
    lang    lang NOT NULL,
    note    text NOT NULL,
    CHECK (octet_length(note) <= 128 * 1024),
    PRIMARY KEY (user_id, hole, lang)
);

CREATE TABLE sessions (
    id        uuid      NOT NULL DEFAULT uuidv4() PRIMARY KEY,
    last_used timestamp NOT NULL DEFAULT TIMEZONE('UTC', NOW()),
    user_id   int       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    browser   text      NOT NULL
);

CREATE TABLE solutions (
    submitted   timestamp NOT NULL DEFAULT TIMEZONE('UTC', NOW()),
    bytes       int       NOT NULL,
    chars       int,
    user_id     int       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    hole        hole      NOT NULL,
    lang        lang      NOT NULL,
    scoring     scoring   NOT NULL,
    failing     bool      NOT NULL DEFAULT false,
    code        text      NOT NULL,
    tested      timestamp NOT NULL DEFAULT TIMEZONE('UTC', NOW()),
    lang_digest bytea     NOT NULL,
    time_ms     smallint  NOT NULL,
    -- Assembly can only be scored on bytes, and they are compiled bytes.
    CHECK ((lang  = 'assembly' AND chars IS NULL AND scoring = 'bytes')
        OR (lang != 'assembly' AND bytes = octet_length(code)
                               AND chars = char_length(code))),
    -- Solutions are limited to 400 KiB, TODO < 128 KiB (not <=).
    CHECK (octet_length(code) <= 409600),
    PRIMARY KEY (user_id, hole, lang, scoring)
);

CREATE TABLE solutions_log (
    submitted timestamp NOT NULL DEFAULT TIMEZONE('UTC', NOW()),
    bytes     int       NOT NULL,
    chars     int,
    user_id   int       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    hole      hole      NOT NULL,
    lang      lang      NOT NULL,
    scoring   scoring   NOT NULL
);

CREATE FUNCTION this_week() RETURNS date AS $$
    SELECT date_trunc('week', TIMEZONE('UTC', NOW()))::date
$$ LANGUAGE SQL;

CREATE TABLE weekly_holes (
    week  date   NOT NULL PRIMARY KEY,
    hole  hole   NOT NULL,
    langs lang[] NOT NULL
);

CREATE TABLE weekly_solves (
    week      date      NOT NULL REFERENCES weekly_holes(week) DEFAULT this_week(),
    user_id   int       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    completed timestamp NOT NULL DEFAULT TIMEZONE('UTC', NOW()),
    PRIMARY KEY (week, user_id)
);

CREATE UNLOGGED TABLE wiki (
    slug    text   NOT NULL PRIMARY KEY,
    section text,
    name    citext NOT NULL,
    html    text   NOT NULL,
    html_v2 text   NOT NULL
);

-- Hole/lang isn't experimental and solution isn't failing.
CREATE VIEW stable_passing_solutions AS
     SELECT solutions.*
       FROM solutions
       JOIN holes ON hole = holes.id
       JOIN langs ON lang = langs.id
      WHERE holes.experiment = 0 AND langs.experiment = 0 AND NOT failing;

CREATE MATERIALIZED VIEW medals AS WITH solutions AS (
    SELECT user_id, hole, lang, scoring, submitted, uses_ai,
           CASE WHEN scoring = 'bytes' THEN bytes ELSE chars END strokes
      FROM stable_passing_solutions
      JOIN users ON id = user_id
), ranks AS (
    SELECT user_id, hole, lang, scoring, submitted, strokes,
           NULL::bool uses_ai,
           COUNT(*) OVER (PARTITION BY hole, lang, scoring),
           RANK() OVER (PARTITION BY hole, lang, scoring ORDER BY strokes)
      FROM solutions
     UNION ALL
    SELECT user_id, hole, lang, scoring, submitted, strokes,
           uses_ai,
           COUNT(*) OVER (PARTITION BY hole, lang, scoring, uses_ai),
           RANK() OVER (PARTITION BY hole, lang, scoring, uses_ai ORDER BY strokes)
      FROM solutions
) SELECT user_id, hole, lang, scoring, submitted, strokes, uses_ai,
         (enum_range(NULL::medal))[rank + 2] medal
    FROM ranks
   WHERE rank < 4
   UNION ALL
  SELECT MIN(user_id) user_id, hole, lang, scoring, MIN(submitted), MIN(strokes), uses_ai, 'diamond'::medal
    FROM ranks
   WHERE rank = 1
GROUP BY hole, lang, scoring, uses_ai
  HAVING COUNT(*) = 1
   UNION ALL
  SELECT user_id, hole, lang, scoring, submitted, strokes, uses_ai, 'unicorn'::medal
    FROM ranks
   WHERE count = 1;

CREATE MATERIALIZED VIEW rankings AS WITH strokes AS (
    select hole, lang, scoring, user_id, submitted, time_ms,
           users.uses_ai                                  golfer_uses_ai,
           holes.experiment != 0                          experimental_hole,
           langs.experiment != 0                          experimental_lang,
           holes.experiment != 0 OR langs.experiment != 0 experimental,
           case when scoring = 'bytes' then bytes else chars end strokes,
           case when scoring = 'bytes' then chars else bytes end other_strokes
      from solutions
      join holes ON hole = holes.id
      join langs ON lang = langs.id
      join users ON user_id = users.id
     where not failing
), min as (
    select hole, scoring, min(strokes)::numeric Sa
      from strokes
     where not experimental
  group by hole, scoring
), min_per_lang as (
    select hole, lang, scoring, min(strokes)::numeric S, sqrt(count(*)) N
     from strokes
     where not experimental
  group by hole, lang, scoring
), bayesian_estimators as (
    select hole, lang, scoring, S,
           ((N + 2) / (N + 3)) * S + (1 / (N + 3)) * Sa Sb
      from min
      join min_per_lang using(hole, scoring)
), points as (
    select hole, lang, scoring, user_id, strokes, other_strokes, submitted,
           experimental_hole, experimental_lang, experimental, time_ms,
           golfer_uses_ai,
           coalesce(round(Sb / strokes * 1000), 0) points,
           coalesce(round(S  / strokes * 1000), 0) points_for_lang
      from strokes
 left join bayesian_estimators using(hole, lang, scoring)
), ranks as (
    select *,
           count(*)     over (partition by hole, lang, scoring) golfers,
           rank()       over (partition by hole, lang, scoring
                                  order by points_for_lang desc, strokes),
           row_number() over (partition by hole, lang, scoring
                                  order by points_for_lang desc, strokes, submitted) row,
           count(*)     over (partition by hole, scoring) golfers_overall,
           rank()       over (partition by hole, scoring
                                  order by points desc, strokes) rank_overall,
           row_number() over (partition by hole, scoring
                                  order by points desc, strokes, submitted) row_overall,
           count(*)     over (partition by hole, lang, scoring, golfer_uses_ai) medal_golfers,
           rank()       over (partition by hole, lang, scoring, golfer_uses_ai
                                  order by points_for_lang desc, strokes) medal_rank,
           rank()       over (partition by hole, scoring, golfer_uses_ai
                                  order by points desc, strokes) medal_rank_overall,
           count(*)     over (partition by hole, lang, scoring, golfer_uses_ai,
                                           strokes) medal_tie_count
      from points
), tie_count as (
    select hole, lang, scoring, strokes, count(*) tie_count
      from strokes
  group by hole, lang, scoring, strokes
) select * from ranks join tie_count using (hole, lang, scoring, strokes);

CREATE MATERIALIZED VIEW points AS WITH max_points_per_hole AS (
    SELECT DISTINCT ON (user_id, hole, scoring)
           points, scoring, strokes, submitted, user_id
      FROM rankings
     WHERE NOT experimental
  ORDER BY user_id, hole, scoring, points DESC, strokes
) SELECT COUNT(*) holes, SUM(points) points, scoring,
         SUM(strokes) strokes, MAX(submitted) submitted, user_id
    FROM max_points_per_hole
GROUP BY user_id, scoring;

-- Needed to refresh concurrently
CREATE UNIQUE INDEX   medals_key ON   medals(user_id, hole, lang, scoring, medal, uses_ai);
CREATE UNIQUE INDEX   points_key ON   points(user_id, scoring);
CREATE UNIQUE INDEX rankings_key ON rankings(user_id, hole, lang, scoring);

-- Used by /golfers/{golfer}/{hole}/{lang}/{scoring}
CREATE INDEX ON solutions_log(user_id, hole, lang, scoring);

-- Used by /stats
CREATE INDEX solutions_hole_key ON solutions(hole, user_id) WHERE NOT failing;
CREATE INDEX solutions_lang_key ON solutions(lang, user_id) WHERE NOT failing;

CREATE ROLE "code-golf" WITH LOGIN;

-- Materialized views. Only owners can refresh.
ALTER MATERIALIZED VIEW medals   OWNER TO "code-golf";
ALTER MATERIALIZED VIEW points   OWNER TO "code-golf";
ALTER MATERIALIZED VIEW rankings OWNER TO "code-golf";

-- Views.
GRANT SELECT ON golfers_with_avatars     TO "code-golf";
GRANT SELECT ON stable_passing_solutions TO "code-golf";

-- Tables.
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE cheevos         TO "code-golf";
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE connections     TO "code-golf";
GRANT SELECT, INSERT, UPDATE         ON TABLE discord_records TO "code-golf";
GRANT SELECT, INSERT, UPDATE         ON TABLE discord_state   TO "code-golf";
GRANT SELECT, INSERT,         DELETE ON TABLE follows         TO "code-golf";
GRANT SELECT, INSERT,         DELETE ON TABLE hides           TO "code-golf";
GRANT SELECT, INSERT, TRUNCATE       ON TABLE holes           TO "code-golf";
GRANT SELECT, INSERT, TRUNCATE       ON TABLE ideas           TO "code-golf";
GRANT SELECT, INSERT, TRUNCATE       ON TABLE langs           TO "code-golf";
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE notes           TO "code-golf";
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE sessions        TO "code-golf";
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE solutions       TO "code-golf";
GRANT SELECT, INSERT                 ON TABLE solutions_log   TO "code-golf";
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE users           TO "code-golf";
GRANT SELECT, INSERT                 ON TABLE weekly_holes    TO "code-golf";
GRANT SELECT, INSERT                 ON TABLE weekly_solves   TO "code-golf";
GRANT SELECT, INSERT, TRUNCATE       ON TABLE wiki            TO "code-golf";
