package mongocfg

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveDBName(t *testing.T) {
	t.Run("DB_NAME이 설정된 경우 해당 값 사용", func(t *testing.T) {
		dbName := "mydb"
		result, err := resolveDBName("mongodb://localhost:27017/other", &dbName)
		require.NoError(t, err)
		assert.Equal(t, "mydb", result)
	})

	t.Run("DB_NAME 미설정 시 URI에서 추출", func(t *testing.T) {
		result, err := resolveDBName("mongodb://localhost:27017/review", nil)
		require.NoError(t, err)
		assert.Equal(t, "review", result)
	})

	t.Run("URI에 쿼리 파라미터가 있는 경우", func(t *testing.T) {
		result, err := resolveDBName("mongodb://localhost:27017/review?authSource=admin", nil)
		require.NoError(t, err)
		assert.Equal(t, "review", result)
	})

	t.Run("멀티 호스트 URI", func(t *testing.T) {
		result, err := resolveDBName("mongodb://h1:27017,h2:27017,h3:27017/review", nil)
		require.NoError(t, err)
		assert.Equal(t, "review", result)
	})

	t.Run("mongodb+srv URI", func(t *testing.T) {
		result, err := resolveDBName("mongodb+srv://cluster.example.com/review", nil)
		require.NoError(t, err)
		assert.Equal(t, "review", result)
	})

	t.Run("DB_NAME 미설정이고 URI에도 DB 없으면 에러", func(t *testing.T) {
		_, err := resolveDBName("mongodb://localhost:27017", nil)
		assert.Error(t, err)
	})

	t.Run("URI에 슬래시만 있고 DB명 없으면 에러", func(t *testing.T) {
		_, err := resolveDBName("mongodb://localhost:27017/", nil)
		assert.Error(t, err)
	})
}
