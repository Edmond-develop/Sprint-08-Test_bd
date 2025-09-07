package main

import (
	"database/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"

	_ "modernc.org/sqlite"
)

func Test_SelectClient_WhenOk(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	clientID := 1

	client, err := selectClient(db, clientID)
	require.NoError(t, err)
	assert.Equal(t, clientID, client.ID)
}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	clientID := -1
	client, err := selectClient(db, clientID)
	require.Error(t, err)
	assert.Empty(t, client.ID, client.FIO, client.Login, client.Birthday)
}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)
	require.NoError(t, err)
	require.NotEmpty(t, id)
	cl.ID = id
	client, err := selectClient(db, cl.ID)
	require.NoError(t, err)
	assert.Equal(t, cl.FIO, client.FIO)
	assert.Equal(t, cl.Login, client.Login)
	assert.Equal(t, cl.Birthday, client.Birthday)
	assert.Equal(t, cl.Email, client.Email)
}

func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	db, err := sql.Open("sqlite", "demo.db")
	require.NoError(t, err)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}
	id, err := insertClient(db, cl)
	require.NoError(t, err)
	require.NotEmpty(t, id)
	_, err = selectClient(db, id)
	require.NoError(t, err)
	err = deleteClient(db, id)
	require.NoError(t, err)
	_, err = selectClient(db, id)
	require.Equal(t, sql.ErrNoRows, err)
}
