package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/mattn/go-sqlite3"
)

var (
	DB         *sql.DB
	Statements = map[string]*sql.Stmt{}
	Mu         sync.Mutex
)

func InitDB() (DB *sql.DB) {
	if _, err := os.Stat("./data"); os.IsNotExist(err) {
		err := os.MkdirAll("./data", 0o777)
		if err != nil {
			panic("Failed to create assets directory")
		}
	}

	path := "./data/newdb.db"
	database, err := sql.Open("sqlite3", path+"?_journal_mode=wal")
	if err != nil {
		panic("Failed to create assets directory")
	}

	driver, err := sqlite3.WithInstance(database, &sqlite3.Config{})
	if err != nil {
		panic("Error: migraton driver failure")
	}

	m, err := migrate.NewWithDatabaseInstance("file://pkg/db/migrations", "sqlite3", driver)
	if err != nil {
		panic("Error: could not open migrations folder")
	}

	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		panic("Error: could not migrate db")
	}

	DB = database
	//CreateTables(DB)
	InitStatements(database)

	return DB
}

func InitStatements(database *sql.DB) {
	for key, query := range Queries {
		stmt, err := database.Prepare(query)
		if err != nil {
			log.Printf("Query failed: %s", query)
			log.Fatal(err)
		}
		Statements[key] = stmt
	}
}

func CreateTables(db *sql.DB) {

	tables := []string{
		`CREATE TABLE IF NOT EXISTS chat_message (
			id           INTEGER  UNIQUE
								  NOT NULL
								  PRIMARY KEY,
			user_from_id INTEGER  REFERENCES user (id) 
								  NOT NULL,
			user_to_id   INTEGER  REFERENCES user (id) 
								  NOT NULL,
			time         DATETIME NOT NULL,
			message      TEXT     NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS chat_status (
			sender   INTEGER REFERENCES user (id) 
							 NOT NULL,
			receiver INTEGER REFERENCES user (id) ON DELETE CASCADE
							 NOT NULL,
			seen     INTEGER DEFAULT (1),
			PRIMARY KEY (
				sender,
				receiver
			)
		)`,
		`CREATE TABLE IF NOT EXISTS session (
			id     INTEGER  NOT NULL
							UNIQUE,
			token  TEXT     NOT NULL,
			expiry DATETIME NOT NULL,
			PRIMARY KEY (
				id
			)
		)`,
		`CREATE TABLE IF NOT EXISTS user (
			"id"	INTEGER NOT NULL UNIQUE,
			"email"	TEXT NOT NULL UNIQUE,
			"username" TEXT NOT NULL UNIQUE,
			"password"	TEXT NOT NULL,
			"birthday"	DATETIME NOT NULL,
			"first_name"	TEXT NOT NULL,
			"last_name"	TEXT NOT NULL,
			"nickname"	TEXT,
			"info"	TEXT,
			"image_path"	TEXT,
			"public"	INTEGER DEFAULT 1,
			is_online  INTEGER DEFAULT (0) 
							   NOT NULL,
			PRIMARY KEY("id" AUTOINCREMENT)
		)`,
		`CREATE TABLE IF NOT EXISTS followers (
			"follower"	INTEGER NOT NULL,
			"followee"	INTEGER NOT NULL,
			PRIMARY KEY("follower","followee"),
			FOREIGN KEY("follower") REFERENCES "user"("id") ON DELETE CASCADE,
			FOREIGN KEY("followee") REFERENCES "user"("id") ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS selected (
			"post_id"	INTEGER NOT NULL,
			"user_id"	INTEGER NOT NULL,
			PRIMARY KEY("post_id","user_id"),
			FOREIGN KEY("post_id") REFERENCES "post"("id") ON DELETE CASCADE,
			FOREIGN KEY("user_id") REFERENCES "user"("id") ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS groups (
			"id"	INTEGER NOT NULL UNIQUE,
			"title"	TEXT NOT NULL,
			"description"	TEXT NOT NULL,
			"image_path"	TEXT DEFAULT "",
			"creator"	INTEGER NOT NULL,
			PRIMARY KEY("id" AUTOINCREMENT)
			FOREIGN KEY("creator") REFERENCES "user"("id")
		)`,
		`CREATE TABLE IF NOT EXISTS group_members (
			"group_id"	INTEGER NOT NULL REFERENCES "group"("id") ON DELETE CASCADE,
			"user_id" INTEGRE NOT NULL REFERENCES  "user"("id") ON DELETE CASCADE,
			CONSTRAINT PK_GroupMembers PRIMARY KEY (group_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS events (
			"id"	INTEGER NOT NULL UNIQUE,
			"title"	TEXT NOT NULL,
			"description"	TEXT NOT NULL,
			"creator"	INTEGER NOT NULL,
			"date"	DATETIME NOT NULL,
			"group_id"	INTEGER NOT NULL,
			"created_at"	DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY("id" AUTOINCREMENT),
			FOREIGN KEY("group_id") REFERENCES "group"("id") ON DELETE CASCADE,
			FOREIGN KEY("creator") REFERENCES "user"("id")
		)`,
		`CREATE TABLE IF NOT EXISTS post (
			"id"	INTEGER NOT NULL UNIQUE,
			"parent_id"	INTEGER DEFAULT NULL,
			"author"	INTEGER NOT NULL, 
			"text"	TEXT NOT NULL,
			"image_path"	TEXT DEFAULT "",
			"visibility"	TEXT NOT NULL DEFAULT "public" CHECK("visibility" = "public" OR "visibility" = "private" OR "visibility" = "selected"),
			"created_at"	DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			"group_id"	INTEGER DEFAULT NULL,
			PRIMARY KEY("id" AUTOINCREMENT),
			FOREIGN KEY("author") REFERENCES "user"("id"),
			FOREIGN KEY("group_id") REFERENCES "group"("id")
		)`,
		`CREATE TABLE IF NOT EXISTS private_message (
			"id"	INTEGER NOT NULL UNIQUE,
			"user_from_id"	INTEGER NOT NULL,
			"user_to_id"	INTEGER NOT NULL,
			"time"	DATETIME NOT NULL,
			"message"	TEXT NOT NULL,
			PRIMARY KEY("id" AUTOINCREMENT),
			FOREIGN KEY("user_from_id") REFERENCES "user"("id"),
			FOREIGN KEY("user_to_id") REFERENCES "user"("id")
		)`,
		`CREATE TABLE IF NOT EXISTS group_message (
			"id"	INTEGER NOT NULL UNIQUE,
			"user_from_id"	INTEGER NOT NULL,
			"group_to_id"	INTEGER NOT NULL,
			"time"	DATETIME NOT NULL,
			"message"	TEXT NOT NULL,
			PRIMARY KEY("id" AUTOINCREMENT),
			FOREIGN KEY("user_from_id") REFERENCES "user"("id"),
			FOREIGN KEY("group_to_id") REFERENCES "groups"("id")
		)`,
		`CREATE TABLE IF NOT EXISTS notifications (
			"notif_id" INTEGER NOT NULL UNIQUE,
			"sender"	INTEGER NOT NULL,
			"receiver"	INTEGER NOT NULL, 
			"type"	TEXT NOT NULL CHECK("type" = "request" OR "type" = "invite" OR "type" = "follow" OR "type"="event"),
			"event_id"	INTEGER DEFAULT 0,
			"group_id"	INTEGER DEFAULT 0,
			"seen" BOOLEAN DEFAULT 0,
			"created_at"	DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY("notif_id" AUTOINCREMENT),
			UNIQUE ("sender", "receiver", "type", "event_id", "group_id"),
			FOREIGN KEY("sender") REFERENCES "user"("id"),
			FOREIGN KEY("receiver") REFERENCES "groups"("id") ON DELETE CASCADE,
			FOREIGN KEY("event_id") REFERENCES "events"("id") ON DELETE CASCADE,
			FOREIGN KEY("group_id") REFERENCES "groups"("id") ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS private_chat_status (
			"sender"	INTEGER NOT NULL,
			"receiver"	INTEGER NOT NULL, 
			"seen" BOOLEAN DEFAULT 0,
			PRIMARY KEY ("sender", "receiver"),
			FOREIGN KEY("sender") REFERENCES "user"("id"),
			FOREIGN KEY("receiver") REFERENCES "user"("id") ON DELETE CASCADE
		)`,

		`CREATE TABLE IF NOT EXISTS group_chat_status (
			"sender"	INTEGER NOT NULL,
			"receiver"	INTEGER NOT NULL, 
			"seen" BOOLEAN DEFAULT 0,
			PRIMARY KEY ("sender", "receiver"),
			FOREIGN KEY("sender") REFERENCES "groups"("id"),
			FOREIGN KEY("receiver") REFERENCES "user"("id") ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS event_status (
			"event_id"	 INTEGER NOT NULL,
			"user_id"  INTEGER NOT NULL,
			"status" BOOLEAN NOT NULL,
			CONSTRAINT PK_EventStatus PRIMARY KEY (event_id, user_id)
		)`,
	}

	for _, c := range tables {
		var table, err = db.Prepare(c)

		if err != nil {
			fmt.Println(err)
		}

		defer table.Close()
		table.Exec()
	}

}
