// ItemList.tsx
import React, { useState, useMemo } from 'react';
import './ItemList.css'; // 如果需要样式可以新建这个文件

// 定义数据类型
interface Item {
    id: number;
    name: string;
    age: number;
    city: string;
}

// 模拟初始数据
const initialData: Item[] = [
    { id: 1, name: '小明', age: 24, city: '台北' },
    { id: 2, name: '小华', age: 31, city: '高雄' },
    { id: 3, name: '阿美', age: 19, city: '台中' },
    { id: 4, name: '小強', age: 28, city: '新北' },
    { id: 5, name: '小芳', age: 22, city: '台南' },
    { id: 6, name: '大雄', age: 35, city: '桃园' },
];

type SortKey = 'name' | 'age' | 'city';

const ItemList: React.FC = () => {
    const [items, setItems] = useState<Item[]>(initialData);
    const [searchText, setSearchText] = useState<string>('');
    const [sortKey, setSortKey] = useState<SortKey | null>(null);
    const [sortDirection, setSortDirection] = useState<'asc' | 'desc'>('asc');

    // 删除某一项
    const handleDelete = (id: number) => {
        setItems(prev => prev.filter(item => item.id !== id));
    };

    // 排序点击处理
    const handleSort = (key: SortKey) => {
        if (sortKey === key) {
            // 第二次点击同一列 → 反向排序
            setSortDirection(prev => prev === 'asc' ? 'desc' : 'asc');
        } else {
            setSortKey(key);
            setSortDirection('asc');
        }
    };

    // 使用 useMemo 优化过滤 + 排序结果
    const filteredAndSortedItems = useMemo(() => {
        let result = [...items];

        // 1. 搜索过滤（不区分大小写）
        if (searchText.trim()) {
            const lowerSearch = searchText.toLowerCase();
            result = result.filter(item =>
                item.name.toLowerCase().includes(lowerSearch) ||
                item.city.toLowerCase().includes(lowerSearch) ||
                String(item.age).includes(lowerSearch)
            );
        }

        // 2. 排序
        if (sortKey) {
            result.sort((a, b) => {
                let aValue = a[sortKey];
                let bValue = b[sortKey];

                // 字符串统一转小写比较
                if (typeof aValue === 'string') {
                    aValue = aValue.toLowerCase();
                    bValue = (bValue as string).toLowerCase();
                }

                if (aValue < bValue) return sortDirection === 'asc' ? -1 : 1;
                if (aValue > bValue) return sortDirection === 'asc' ? 1 : -1;
                return 0;
            });
        }

        return result;
    }, [items, searchText, sortKey, sortDirection]);

    return (
        <div className="item-list-container">
            <h2>人员列表</h2>

            {/* 搜索框 */}
            <div className="controls">
                <input
                    type="text"
                    placeholder="搜索姓名、年龄、城市..."
                    value={searchText}
                    onChange={e => setSearchText(e.target.value)}
                    className="search-input"
                />
            </div>

            <table>
                <thead>
                    <tr>
                        <th>ID</th>
                        <th onClick={() => handleSort('name')} className="sortable">
                            姓名 {sortKey === 'name' && (sortDirection === 'asc' ? '↑' : '↓')}
                        </th>
                        <th onClick={() => handleSort('age')} className="sortable">
                            年龄 {sortKey === 'age' && (sortDirection === 'asc' ? '↑' : '↓')}
                        </th>
                        <th onClick={() => handleSort('city')} className="sortable">
                            城市 {sortKey === 'city' && (sortDirection === 'asc' ? '↑' : '↓')}
                        </th>
                        <th>操作</th>
                    </tr>
                </thead>
                <tbody>
                    {filteredAndSortedItems.length === 0 ? (
                        <tr>
                            <td colSpan={5} style={{ textAlign: 'center', color: '#999' }}>
                                暂无匹配数据
                            </td>
                        </tr>
                    ) : (
                        filteredAndSortedItems.map(item => (
                            <tr key={item.id}>
                                <td>{item.id}</td>
                                <td>{item.name}</td>
                                <td>{item.age}</td>
                                <td>{item.city}</td>
                                <td>
                                    <button
                                        onClick={() => handleDelete(item.id)}
                                        className="delete-btn"
                                    >
                                        删除
                                    </button>
                                </td>
                            </tr>
                        ))
                    )}
                </tbody>
            </table>

            <p style={{ marginTop: '1rem', color: '#666' }}>
                共 {filteredAndSortedItems.length} 条记录
            </p>
        </div>
    );
};

export default ItemList;