package tests

import (
	"log"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hamstersnore/chirpy/internal/auth"
)

func TestMakeJWT(t *testing.T) {
	type testInput struct {
		userId   uuid.UUID
		secret   string
		duration time.Duration
	}

	type testCase struct {
		input    testInput
		expected bool
	}

	var cases []testCase

	case1_userId, err := uuid.Parse("1efe3ff3-6224-4d4f-80d5-4a92f196588e")
	if err != nil {
		log.Printf("%v", err)
		t.Error()
	}
	case1_duration, err := time.ParseDuration("5s")
	if err != nil {
		t.Error()
	}
	cases = append(cases, testCase{
		input: testInput{
			userId:   case1_userId,
			secret:   "snhfgkjsdn",
			duration: case1_duration,
		},
		expected: true,
	})

	actual, err := auth.MakeJWT(cases[0].input.userId, cases[0].input.secret, cases[0].input.duration)
	if err != nil {
		t.Errorf("%v", err)
	}
	if len(actual) == 0 {
		t.Error("Wrong token length")
	}
}

func TestValidateJWT(t *testing.T) {

}

func TestGetBearerToken(t *testing.T) {
	headers := make(map[string][]string)
	headers["Authorization"] = append(headers["Authorization"], "Bearer qwertyuiop")
	actual, err := auth.GetBearerToken(headers)
	if err != nil {
		t.Error(err)
	}
	if actual != "qwertyuiop" {
		t.Error("Not coincident")
	}
}
