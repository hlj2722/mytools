// frontend/src/components/DirectoryPicker.tsx
import { useState } from 'react';

// 自動生成的綁定（通常在 wailsjs/go/main/App.ts）
import { SelectDirectory } from '../../wailsjs/go/main/App'; // 調整路徑根據你的專案




export default function DirectoryPicker() {
    const [selectedDir, setSelectedDir] = useState<string>('');
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const handlePickDirectory = async () => {
        setLoading(true);
        setError(null);

        try {
            const path = await SelectDirectory();
            if (path) {
                setSelectedDir(path);
                console.log('选择文件夹：', path);
                // 你可以在這裡做後續處理，例如顯示路徑、讀取檔案列表等
            } else {
                console.log('使用者取消选择');
            }
        } catch (err: any) {
            console.error('选择文件夹：失敗:', err);
            setError('无法开启文件夹选择器：' + (err?.message || '未知错误'));
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="p-4 space-y-4">
            <button
                onClick={handlePickDirectory}
                disabled={loading}
                className={`
          px-4 py-2 rounded
          ${loading
                        ? 'bg-gray-400 cursor-not-allowed'
                        : 'bg-blue-600 hover:bg-blue-700 text-white'}
        `}
            >
                {loading ? '开启中...' : '选择文件夹'}
            </button>

            {selectedDir && (
                <div className="mt-4 p-3 bg-gray-100 rounded border border-gray-300">
                    <p className="font-medium">已选择文件夾：</p>
                    <p className="text-sm break-all text-gray-700">{selectedDir}</p>
                </div>
            )}

            {error && (
                <div className="mt-2 p-3 bg-red-100 text-red-700 rounded border border-red-300">
                    {error}
                </div>
            )}
        </div>
    );
}