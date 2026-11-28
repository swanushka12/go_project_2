package main
import "testing"

func filledSlice(size, value int) []int {
	data := make([]int, size)
	for i := range data {
		data[i] = value
	}

	return data
}

func TestRandomElements(t *testing.T) {
	cases := []struct {
		name string
		size int
		length int
	}{
		{name: "нулевой размер", size: 0, length: 0},
		{name: "отрицательный размер", size: -5, length: 0},
		{name: "один элемент", size: 1, length: 1},
		{name: "1 000 000 элементов", size: 1000000, length: 1000000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := generateRandomElements(tc.size)

			if len(got) != tc.length {
				t.Fatalf("длина слайса = %d, должна быть %d", len(got), tc.length)
			}
			for i, v := range got {
				if v <= 0 {
					t.Errorf("элемент %d = %d, должно быть положительное число", i, v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	cases := []struct {
		name string
		data []int
		want int
	}{
		{name: "неинициализированный слайс", data: nil, want: 0},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "один элемент", data: []int{42}, want: 42},
		{name: "два элемента", data: []int{3, 7}, want: 7},
		{name: "максимум в начале", data: []int{9, 1, 2, 3}, want: 9},
		{name: "максимум в середине", data: []int{1, 2, 9, 3, 4}, want: 9},
		{name: "максимум в конце", data: []int{1, 2, 3, 9}, want: 9},
		{name: "одинаковые элементы", data: []int{5, 5, 5, 5}, want: 5},
		{name: "повторяющийся максимум", data: []int{1, 9, 2, 9}, want: 9},
		{name: "отрицательные числа", data: []int{-5, -2, -9}, want: -2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := maximum(tc.data); got != tc.want {
				t.Errorf("maximum(%v) = %d, должно быть %d", tc.data, got, tc.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	cases := []struct {
		name string
		data []int
		want int
	}{
		{name: "неинициализированный-слайс", data: nil, want: 0},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "один элемент", data: []int{42}, want: 42},
		{name: "элементов меньше, чем частей", data: []int{3, 1, 4, 1, 5}, want: 5},
		{name: "ровно по числу частей", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "длина делится нацело", data: filledSlice(CHUNKS*4, 1), want: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := maxChunks(tc.data); got != tc.want {
				t.Errorf("maxChunks(%v) = %d, должно быть %d", tc.data, got, tc.want)
			}
		})
	}
}

// максимум при любой позиции
func TestMaxPosition(t *testing.T) {
	const wantMax = 999

	sizes := []int{CHUNKS, CHUNKS + 1, CHUNKS*3 + 5, CHUNKS * 4, CHUNKS*4 - 1}

	for _, size := range sizes {
		for pos := 0; pos < size; pos++ {
			data := filledSlice(size, 1)
			data[pos] = wantMax

			if got := maxChunks(data); got != wantMax {
				t.Fatalf("размер %d, максимум на позиции %d: получили %d, должно быть %d",
					size, pos, got, wantMax)
			}
		}
	}
}

// многопоточная версия и однопоточная
func TestVersions(t *testing.T) {
	sizes := []int{0, 1, 7, 8, 9, 15, 16, 17, 100, 1001, 10_007}

	for _, size := range sizes {
		data := generateRandomElements(size)

		want := maximum(data)
		if got := maxChunks(data); got != want {
			t.Errorf("размер %d: maxChunks = %d, maximum = %d", size, got, want)
		}
	}
}