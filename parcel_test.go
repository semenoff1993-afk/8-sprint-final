package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// Подключаемся к БД
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// Шаг 1: Добавляем посылку (Add)
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)
	
	// Присваиваем полученный ID нашей посылке, чтобы потом сравнивать
	parcel.Number = id

	// Шаг 2: Получаем посылку (Get) и проверяем, что данные совпадают
	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	assert.Equal(t, parcel, storedParcel)

	// Шаг 3: Удаляем посылку (Delete)
	err = store.Delete(id)
	require.NoError(t, err)

	// Шаг 4: Проверяем, что посылка действительно удалилась (Get должен вернуть ошибку отсутствия строк)
	_, err = store.Get(id)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// Добавляем посылку
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// Меняем адрес (SetAddress)
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	// Проверяем, что адрес действительно изменился
	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	assert.Equal(t, newAddress, storedParcel.Address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// Добавляем посылку
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// Меняем статус (SetStatus) на "sent"
	newStatus := ParcelStatusSent
	err = store.SetStatus(id, newStatus)
	require.NoError(t, err)

	// Проверяем, что статус действительно изменился
	storedParcel, err := store.Get(id)
	require.NoError(t, err)
	assert.Equal(t, newStatus, storedParcel.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// Генерируем уникального клиента, чтобы тесты не пересекались с другими данными
	client := rand.Intn(10_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// Добавляем 3 посылки одному клиенту
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	// Получаем посылки по ID клиента (GetByClient)
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	// Проверяем, что вернулось ровно 3 посылки
	require.Len(t, storedParcels, len(parcels))

	// Проверяем каждую посылку
	for _, p := range storedParcels {
		expected, ok := parcelMap[p.Number]
		require.True(t, ok)
		assert.Equal(t, expected, p)
	}
}