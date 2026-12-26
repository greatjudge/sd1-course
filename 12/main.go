package main

import "fmt"

func main() {
	fmt.Println(max(-10, -4))
}

/*
{true} res := max(a, b) {res = max(|a|, |b|)}

док-во:
до if по уже доказанному для abs:
aAbs = |a|, bAbs = |b|
{true} ... {aAbs = |a|, bAbs = |b|}

начиная с if рассмотрим тройку
{aAbs = |a|, bAbs = |b|} ... {res = max(|a|, |b|)}

res = max(aAbs, bAbs) <=> (res = aAbs and aAbs > bAbs) or (res = bAbs and aAbs <= bAbs)
1) aAbs > bAbs. тогда условие if верно и вернется aAbs. Утверждение будет (true and true) or (false and false) = true
2) aAbs <= bAbs. тогда условение if ложно и вернется bAbs. утверждение будет (false and false) or (true and true) = true
Других соотношений aAbs и bAbs нет. А max(aAbs, bAbs) = max(|a|, |b|) в силу предусловия.

при объединении троек
{true} ... {aAbs = |a|, bAbs = |b|}
{aAbs = |a|, bAbs = |b|} ... {res = max(|a|, |b|)}

Получим
{true} res := max(a, b) {res = max(|a|, |b|)}
*/
func max(a, b int) int {
	aAbs := abs(a)
	bAbs := abs(b)

	if aAbs > bAbs {
		return aAbs
	}

	return bAbs
}

/*
{x = n} res := abs(x) {res = |n|}

док-во:
res = |n| <=> (n >= 0 and res = n) or (n < 0 and res = -n)
1) пусть n < 0. Тогда x < 0, и вернется -x, res будет равен -n. Значеит постусловие будет равно (false and false) or (true and true) = true
2) пусть n >= 0. Тогда x >= 0, и вернется x. res будет равен n. Значит постусловие будет равно (true and true) or (false and false) = true
Других значений n нет. Доказали, что при всех значениях n, допустимых предусловием, выполняется постусловие.
*/
func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}
