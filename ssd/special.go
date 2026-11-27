package main

// isConnected перевіряє, чи утворюють усі ввімкнені сегменти єдину суцільну фігуру
func isConnected(x uint8) bool {
	if x == 0 {
		return true // порожній індикатор (NULL)
	}

	// Знаходимо перший увімкнений сегмент як стартову точку обходу
	all := []byte("abcdefg")
	var start byte
	var totalOn int
	for _, b := range all {
		if segmentIsOn(x, b) {
			if start == 0 {
				start = b
			}
			totalOn++
		}
	}

	// Обхід графа в ширину (BFS) через фізичні контакти сегментів
	adj := map[byte]string{
		'a': "bfg",
		'b': "acg",
		'c': "bdg",
		'd': "ceg",
		'e': "dfg",
		'f': "aeg",
		'g': "abcdef",
	}

	visited := make(map[byte]bool)
	queue := []byte{start}
	visited[start] = true

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, next := range []byte(adj[curr]) {
			if segmentIsOn(x, next) && !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	return len(visited) == totalOn
}

// generateSpecialCandidates повертає всі суцільні символи без вертикальних осей
func generateSpecialCandidates() []uint8 {
	var vs []uint8
	const n = 1 << 7

	for i := 0; i < n; i++ {
		v := uint8(i)

		// Відкидаємо все, що має ліву (fe) або праву (bc) вертикальну вісь
		if segmentsAnd(v, 'f', 'e') || segmentsAnd(v, 'b', 'c') {
			continue
		}

		// Залишаємо лише суцільні фігури (плюс порожній 0)
		if !isConnected(v) {
			continue
		}

		vs = append(vs, v)
	}

	// Сортуємо тим самим sorter1 — від найпростіших рисок до складних фігур
	sorter1(vs).Sort()
	return vs
}
