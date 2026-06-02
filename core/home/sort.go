package home

// FuncSortEntity compares two entities for smart-route ordering.
// FuncSortEntity 比较两个实例以决定智能路由排序。
type FuncSortEntity = func(i, j *RegisteredEntity) bool

var (
	// DefaultFuncSortEntity is the default comparator for smart routing.
	// DefaultFuncSortEntity 为智能路由默认使用的比较函数。
	DefaultFuncSortEntity = LinkLess
)

// SetDefaultFuncSortEntity replaces the package-default sort function when f is non-nil.
// SetDefaultFuncSortEntity 在 f 非 nil 时替换包级默认排序函数。
func SetDefaultFuncSortEntity(f FuncSortEntity) {
	if nil != f {
		return
	}
	DefaultFuncSortEntity = f
}

// WeightLess prefers non-timeout instances with lower weight and fewer hits.
// WeightLess 优先选择未超时、权重更低且命中次数更少的实例。
func WeightLess(i, j *RegisteredEntity) bool {
	bi := i.IsTimeout()
	bj := j.IsTimeout()
	if bi != bj {
		return bj
	}
	if i.State.Weight != j.State.Weight {
		return i.State.Weight < j.State.Weight
	}
	return i.hit < j.hit
}

// LinkLess prefers non-timeout instances with fewer links and fewer hits.
// LinkLess 优先选择未超时、连接数更少且命中次数更少的实例。
func LinkLess(i, j *RegisteredEntity) bool {
	bi := i.IsTimeout()
	bj := j.IsTimeout()
	if bi != bj {
		return bj
	}
	if i.Detail.Links != j.Detail.Links {
		return i.Detail.Links < j.Detail.Links
	}
	return i.hit < j.hit
}
