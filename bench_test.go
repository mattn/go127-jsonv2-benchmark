package jsonbench

import (
	jsonv1 "encoding/json"
	jsonv2 "encoding/json/v2"
	"testing"
)

type Address struct {
	Street string `json:"street"`
	City   string `json:"city"`
	Zip    string `json:"zip"`
}

type Person struct {
	ID        int               `json:"id"`
	Name      string            `json:"name"`
	Email     string            `json:"email"`
	Active    bool              `json:"active"`
	Score     float64           `json:"score"`
	Tags      []string          `json:"tags"`
	Address   Address           `json:"address"`
	Metadata  map[string]string `json:"metadata"`
	Friends   []int             `json:"friends"`
}

func makePeople(n int) []Person {
	people := make([]Person, n)
	for i := range people {
		people[i] = Person{
			ID:     i,
			Name:   "Person Number That Is Fairly Long",
			Email:  "person.with.long.email@example.com",
			Active: i%2 == 0,
			Score:  3.14159 * float64(i),
			Tags:   []string{"alpha", "beta", "gamma", "delta"},
			Address: Address{
				Street: "1234 Some Reasonably Long Street Name",
				City:   "Tokyo",
				Zip:    "100-0001",
			},
			Metadata: map[string]string{
				"created": "2024-01-01T00:00:00Z",
				"source":  "benchmark",
				"region":  "ap-northeast-1",
			},
			Friends: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		}
	}
	return people
}

var (
	people    = makePeople(1000)
	jsonBytes []byte
)

func init() {
	jsonBytes, _ = jsonv1.Marshal(people)
}

func BenchmarkMarshalV1(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(jsonBytes)))
	for b.Loop() {
		if _, err := jsonv1.Marshal(people); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMarshalV2(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(jsonBytes)))
	for b.Loop() {
		if _, err := jsonv2.Marshal(people); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUnmarshalV1(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(jsonBytes)))
	for b.Loop() {
		var out []Person
		if err := jsonv1.Unmarshal(jsonBytes, &out); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkUnmarshalV2(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(jsonBytes)))
	for b.Loop() {
		var out []Person
		if err := jsonv2.Unmarshal(jsonBytes, &out); err != nil {
			b.Fatal(err)
		}
	}
}
