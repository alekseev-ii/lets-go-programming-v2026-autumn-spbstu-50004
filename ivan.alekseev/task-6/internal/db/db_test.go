package db

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	//t.Parallel()

	t.Run("testNew", func(t *testing.T) {
		mockDB, _, _ := sqlmock.New()
		defer func(mockDB *sql.DB) {
			err := mockDB.Close()
			if err != nil {
				panic(fmt.Errorf("close mockDB: %w", err))
			}
		}(mockDB)

		New(mockDB)
	})
}

func TestDBService_GetNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		rows     *sqlmock.Rows
		queryErr error
		want     []string
		wantErr  bool
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name0").
				AddRow("name1"),
			queryErr: nil,
			want:     []string{"name0", "name1"},
			wantErr:  false,
		},
		{
			name:     "query error",
			rows:     nil,
			queryErr: errors.New("boom"),
			want:     nil,
			wantErr:  true,
		},
		{
			name:     "scan error",
			rows:     sqlmock.NewRows([]string{"name"}).AddRow(nil),
			queryErr: nil,
			want:     nil,
			wantErr:  true,
		},
		{
			name: "next error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name0").
				AddRow("name1").
				RowError(1, errors.New("row err")),
			queryErr: nil,
			want:     nil,
			wantErr:  true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func(mockDB *sql.DB) {
				err := mockDB.Close()
				if err != nil {
					panic(fmt.Errorf("close mockDB: %w", err))
				}
			}(mockDB)

			exp := mock.ExpectQuery("SELECT name FROM users")
			if testCase.queryErr != nil {
				exp.WillReturnError(testCase.queryErr)
			} else {
				exp.WillReturnRows(testCase.rows)
			}

			got, err := New(mockDB).GetNames()

			if testCase.wantErr {
				require.Error(t, err)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, testCase.want, got)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDBService_GetUniqueNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		rows     *sqlmock.Rows
		queryErr error
		want     []string
		wantErr  bool
	}{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name0").
				AddRow("name1"),
			queryErr: nil,
			want:     []string{"name0", "name1"},
			wantErr:  false,
		},
		{
			name:     "query error",
			rows:     nil,
			queryErr: errors.New("boom"),
			want:     nil,
			wantErr:  true,
		},
		{
			name:     "scan error",
			rows:     sqlmock.NewRows([]string{"name"}).AddRow(nil),
			queryErr: nil,
			want:     nil,
			wantErr:  true,
		},
		{
			name: "next error",
			rows: sqlmock.NewRows([]string{"name"}).
				AddRow("name0").
				AddRow("name1").
				RowError(1, errors.New("row err")),
			queryErr: nil,
			want:     nil,
			wantErr:  true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			mockDB, mock, err := sqlmock.New()
			require.NoError(t, err)
			defer func(mockDB *sql.DB) {
				err := mockDB.Close()
				if err != nil {
					panic(fmt.Errorf("close mockDB: %w", err))
				}
			}(mockDB)

			exp := mock.ExpectQuery("SELECT DISTINCT name FROM users")
			if testCase.queryErr != nil {
				exp.WillReturnError(testCase.queryErr)
			} else {
				exp.WillReturnRows(testCase.rows)
			}
		})
	}
}
