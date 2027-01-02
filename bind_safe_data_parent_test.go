package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// The safe data holds both "user" and "user.name" here. The filtered sub value must
// win, whatever the map order is, and the source data must not change.
func TestValidResult_BindSafeData_parentAndSubKey(t *testing.T) {
	type profile struct {
		User struct {
			Name string `json:"name"`
			Age  int    `json:"age"`
			Addr struct {
				City string `json:"city"`
			} `json:"addr"`
		} `json:"user"`
	}

	// the order of a map is random: repeat, to see each order
	for i := 0; i < 100; i++ {
		addr := map[string]string{"city": " cd "}
		user := map[string]any{"name": " tom ", "age": 3, "tags": []any{"a", nil}, "addr": addr}

		v := Map(map[string]any{"user": user})
		v.FilterRule("user.name", "trim|upper")
		v.FilterRule("user.addr.city", "trim")
		v.StringRules(MS{"user": "required", "user.name": "required", "user.addr.city": "required"})

		r := v.ValidateR()
		assert.True(t, r.IsOK())

		var got profile
		assert.NoErr(t, r.BindSafeData(&got))
		assert.Eq(t, "TOM", got.User.Name)
		assert.Eq(t, 3, got.User.Age)
		assert.Eq(t, "cd", got.User.Addr.City)

		assert.Eq(t, " tom ", user["name"])
		assert.Eq(t, " cd ", addr["city"])
		if t.Failed() {
			return
		}
	}
}
