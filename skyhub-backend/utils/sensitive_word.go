package utils

import (
	"strings"
	"sync"
)

// TrieNode 前缀树节点
type TrieNode struct {
	Children map[rune]*TrieNode
	IsEnd    bool
}

// SensitiveFilter 敏感词过滤器
type SensitiveFilter struct {
	Root *TrieNode
	mu   sync.RWMutex
}

// NewSensitiveFilter 创建敏感词过滤器
func NewSensitiveFilter() *SensitiveFilter {
	return &SensitiveFilter{
		Root: &TrieNode{Children: make(map[rune]*TrieNode)},
	}
}

// AddWord 添加敏感词
func (f *SensitiveFilter) AddWord(word string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	node := f.Root
	for _, char := range word {
		if _, exists := node.Children[char]; !exists {
			node.Children[char] = &TrieNode{Children: make(map[rune]*TrieNode)}
		}
		node = node.Children[char]
	}
	node.IsEnd = true
}

// RemoveWord 移除敏感词
func (f *SensitiveFilter) RemoveWord(word string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.removeWord(f.Root, word, 0)
}

func (f *SensitiveFilter) removeWord(node *TrieNode, word string, index int) bool {
	if index == len(word) {
		if !node.IsEnd {
			return false
		}
		node.IsEnd = false
		return len(node.Children) == 0
	}

	char := rune(word[index])
	child, exists := node.Children[char]
	if !exists {
		return false
	}

	shouldDelete := f.removeWord(child, word, index+1)
	if shouldDelete {
		delete(node.Children, char)
		return !node.IsEnd && len(node.Children) == 0
	}
	return false
}

// Filter 过滤敏感词，替换为*
func (f *SensitiveFilter) Filter(text string) string {
	f.mu.RLock()
	defer f.mu.RUnlock()

	var result strings.Builder
	runes := []rune(text)
	i := 0

	for i < len(runes) {
		node := f.Root
		j := i
		lastMatchEnd := -1

		for j < len(runes) {
			child, exists := node.Children[runes[j]]
			if !exists {
				break
			}
			node = child
			if node.IsEnd {
				lastMatchEnd = j
			}
			j++
		}

		if lastMatchEnd != -1 {
			// 替换匹配到的敏感词
			for k := i; k <= lastMatchEnd; k++ {
				result.WriteRune('*')
			}
			i = lastMatchEnd + 1
		} else {
			result.WriteRune(runes[i])
			i++
		}
	}

	return result.String()
}

// ContainsSensitiveWord 检查是否包含敏感词
func (f *SensitiveFilter) ContainsSensitiveWord(text string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()

	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		node := f.Root
		for j := i; j < len(runes); j++ {
			child, exists := node.Children[runes[j]]
			if !exists {
				break
			}
			node = child
			if node.IsEnd {
				return true
			}
		}
	}
	return false
}

// 全局敏感词过滤器
var GlobalSensitiveFilter = NewSensitiveFilter()
