package character_anime_link_processor

// Schema is one anime_character_anime_link row as Debezium sends it.
//
// Everything but the key is a pointer. A delete's before image carries only
// the primary key unless the source table has REPLICA IDENTITY FULL, so the
// other columns can arrive as null even though they are NOT NULL at source.
type Schema struct {
	ID            string  `json:"id"`
	AnimeID       *string `json:"anime_id"`
	CharacterID   *string `json:"character_id"`
	CharacterName *string `json:"character_name"`
	Role          *string `json:"role"`
	CreatedAt     *int64  `json:"created_at"`
	UpdatedAt     *int64  `json:"updated_at"`
}

type Source struct {
	Version   string      `json:"version"`
	Connector string      `json:"connector"`
	Name      string      `json:"name"`
	TsMs      int64       `json:"ts_ms"`
	Snapshot  string      `json:"snapshot"`
	Db        string      `json:"db"`
	Sequence  string      `json:"sequence"`
	Schema    string      `json:"schema"`
	Table     string      `json:"table"`
	TxId      int         `json:"txId"`
	Lsn       int         `json:"lsn"`
	Xmin      interface{} `json:"xmin"`
}

type Payload struct {
	Before *Schema `json:"before"`
	After  *Schema `json:"after"`
	Source Source  `json:"source"`
}
