package main

// generateSpecialCandidates повертає всі суцільні символи без вертикальних осей
func generateSpecialCandidates1() []uint8 {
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

// generateSpecialCandidates повертає всі суцільні символи без вертикальних осей
func generateSpecialCandidates2() []uint8 {
	var vs []uint8
	const n = 1 << 7

	for i := 0; i < n; i++ {
		v := uint8(i)

		// if segmentsAnd(v, 'f', 'e') || segmentsAnd(v, 'b', 'c') {
		// 	continue
		// }

		if segmentsAnd(v, 'f', 'b') || not(segmentsOr(v, 'f', 'b')) {
			continue
		}

		if segmentsAnd(v, 'e', 'c') || not(segmentsOr(v, 'e', 'c')) {
			continue
		}

		// Залишаємо лише суцільні фігури (плюс порожній 0)
		if !(isConnected(v)) {
			continue
		}

		vs = append(vs, v)
	}

	// Сортуємо тим самим sorter1 — від найпростіших рисок до складних фігур
	sorter1(vs).Sort()
	return vs
}

func generateSpecialCandidates3() []uint8 {
	var vs []uint8
	const n = 1 << 7

	for i := 0; i < n; i++ {
		v := uint8(i)

		// Залишаємо лише суцільні фігури (плюс порожній 0)
		if !(isConnected(v)) {
			continue
		}

		if onNumber(v) < 4 {
			continue
		}

		vs = append(vs, v)
	}

	// Сортуємо тим самим sorter1 — від найпростіших рисок до складних фігур
	sorter1(vs).Sort()
	return vs
}
