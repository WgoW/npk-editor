package npk

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const npkEntrySize = 264 // 索引条目：Offset(4) + Length(4) + 加密路径(256)

// SwapEntryPaths 在磁盘上执行外观双向替换（换名互换）：只改写文件索引中
// pathA / pathB 对应两个条目的加密路径字段，并重算文件头哈希；
// 偏移、长度与全部 IMG 数据字节保持逐字原样，不发生任何重编码，
// 因此对任意 IMG 版本（含 Ver5）都是无损的。
// fileA 与 fileB 可以相同（同文件内互换）。
// 先对所有涉及文件做只读校验，全部通过后才开始写入，避免写一半失败。
func SwapEntryPaths(fileA, pathA, fileB, pathB string) error {
	if fileA == "" || fileB == "" {
		return errors.New("未指定 NPK 文件路径")
	}
	if pathA == "" || pathB == "" {
		return errors.New("分包路径不能为空")
	}
	if fileA == fileB && pathA == pathB {
		return errors.New("两个换点完全相同，无需互换")
	}

	type job struct {
		filePath string
		repl     map[string]string
	}
	jobs := []job{{filePath: fileA, repl: map[string]string{pathA: pathB}}}
	if fileB == fileA {
		jobs[0].repl[pathB] = pathA
	} else {
		jobs = append(jobs, job{filePath: fileB, repl: map[string]string{pathB: pathA}})
	}

	plans := make([]*entryPatchPlan, len(jobs))
	for i, j := range jobs {
		plan, err := planEntryPathReplacement(j.filePath, j.repl)
		if err != nil {
			return err
		}
		plans[i] = plan
	}
	for _, p := range plans {
		if err := p.apply(); err != nil {
			return err
		}
	}
	return nil
}

// entryPatchPlan 描述完成一次路径替换所需的最小写入集合：索引路径字段 + 头部哈希
type entryPatchPlan struct {
	filePath string
	entries  []byte // 替换后的索引条目区（count*264 字节）
	hashAt   int64
	hash     []byte
}

// planEntryPathReplacement 只读校验并规划替换：
// replacements 中每个旧路径必须在文件中恰好存在一次；替换后文件内不得出现重复路径；
// 所有条目偏移必须位于头部之后（确认布局符合预期才允许写入）。
func planEntryPathReplacement(filePath string, repl map[string]string) (*entryPatchPlan, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	head := make([]byte, 20)
	if _, err := io.ReadFull(f, head); err != nil {
		return nil, fmt.Errorf("读取 %s 文件头失败: %w", filePath, err)
	}
	if !bytes.Equal(head[:16], append([]byte(NPK_FLAG), 0)) {
		return nil, fmt.Errorf("%s 不是有效的 NPK 文件", filePath)
	}
	count := binary.LittleEndian.Uint32(head[16:20])
	if count == 0 || count > 100000 {
		return nil, fmt.Errorf("%s 索引条目数量异常: %d", filePath, count)
	}

	entries := make([]byte, int64(count)*npkEntrySize)
	if _, err := io.ReadFull(f, entries); err != nil {
		return nil, fmt.Errorf("读取 %s 索引失败: %w", filePath, err)
	}

	hashAt := int64(20 + len(entries))
	slots := make(map[string]int)
	finalPaths := make([]string, count)
	for i := range finalPaths {
		base := i * npkEntrySize
		if off := int64(binary.LittleEndian.Uint32(entries[base:])); off < hashAt+32 {
			return nil, fmt.Errorf("%s 索引布局无法识别，拒绝修改", filePath)
		}
		p := DecryptPath(entries[base+8 : base+npkEntrySize])
		finalPaths[i] = p
		if _, ok := repl[p]; ok {
			if _, dup := slots[p]; dup {
				return nil, fmt.Errorf("%s 中存在多条 %s 索引条目，无法安全替换", filePath, p)
			}
			slots[p] = i
		}
	}
	for old := range repl {
		if _, ok := slots[old]; !ok {
			return nil, fmt.Errorf("在 %s 中未找到分包 %s", filePath, old)
		}
	}

	for old, slot := range slots {
		newPath := repl[old]
		finalPaths[slot] = newPath
		base := slot * npkEntrySize
		copy(entries[base+8:base+npkEntrySize], EncryptPath(newPath))
	}

	seen := make(map[string]bool, count)
	for _, p := range finalPaths {
		if seen[p] {
			return nil, fmt.Errorf("互换后 %s 将出现重复路径 %s，已拒绝", filePath, p)
		}
		seen[p] = true
	}

	indexData := append(append([]byte{}, head...), entries...)
	return &entryPatchPlan{
		filePath: filePath,
		entries:  entries,
		hashAt:   hashAt,
		hash:     CompileHash(indexData),
	}, nil
}

func (p *entryPatchPlan) apply() error {
	f, err := os.OpenFile(p.filePath, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("打开 %s 写入失败: %w", p.filePath, err)
	}
	defer f.Close()
	if _, err := f.WriteAt(p.entries, 20); err != nil {
		return fmt.Errorf("写入 %s 索引失败: %w", p.filePath, err)
	}
	if _, err := f.WriteAt(p.hash, p.hashAt); err != nil {
		return fmt.Errorf("写入 %s 哈希失败: %w", p.filePath, err)
	}
	return nil
}
