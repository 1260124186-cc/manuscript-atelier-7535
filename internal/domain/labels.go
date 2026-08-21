package domain

import "strings"

type LabelSet []string

func NewLabelSet(values ...string) LabelSet {
	result := LabelSet{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !result.Contains(value) {
			result = append(result, value)
		}
	}
	return result
}
func (l LabelSet) Contains(value string) bool {
	for _, item := range l {
		if item == value {
			return true
		}
	}
	return false
}
func (l LabelSet) Sorted() LabelSet {
	result := append(LabelSet(nil), l...)
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j] < result[i] {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result
}
func (l LabelSet) Join(separator string) string { return strings.Join(l, separator) }
func (l LabelSet) Empty() bool                  { return len(l) == 0 }
func (l LabelSet) Clone() LabelSet              { return append(LabelSet(nil), l...) }
func NormalizeLabels(values []string) LabelSet  { return NewLabelSet(values...) }
func MergeLabels(left, right LabelSet) LabelSet {
	result := left.Clone()
	for _, value := range right {
		if !result.Contains(value) {
			result = append(result, value)
		}
	}
	return result
}
func RemoveLabel(values LabelSet, target string) LabelSet {
	result := LabelSet{}
	for _, value := range values {
		if value != target {
			result = append(result, value)
		}
	}
	return result
}
func HasAny(values LabelSet, targets ...string) bool {
	for _, target := range targets {
		if values.Contains(target) {
			return true
		}
	}
	return false
}
func LabelsForStatus(status RevisionStatus) LabelSet {
	switch status {
	case RevisionApproved:
		return NewLabelSet("reviewed", "publishable")
	case RevisionReturned:
		return NewLabelSet("needs-attention")
	default:
		return NewLabelSet("pending")
	}
}
