import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Play, Search, Square, } from "lucide-react";
import type React from "react";
import { useEffect, useState, ChangeEvent } from "react";
import { EmbedLyric } from "../../../wailsjs/go/main/App";
import { toast } from "sonner";
import { FormEvent } from 'react';
import { EventsOn } from '../../../wailsjs/runtime/runtime';  // 路徑依你的專案調整
import { SelectDirectory } from '../../../wailsjs/go/main/App'; // 調整路徑根據你的專案
import { Switch } from "@/components/ui/switch";
import { Label } from "@/components/ui/label";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Info, Save, RotateCcw } from "lucide-react";
import { useSettings } from "@/contexts/SettingsContext";
const EmbedLyricCard: React.FC = () => {
    const [status, setStatus] = useState("");
    const Action = "嵌入歌词"
    const TaskKey = "embed_lyric_task"

    useEffect(() => {
        // 監聽完成事件
        const splitAudioDone = EventsOn(TaskKey + ':completed', (msg: string) => {
            setStatus("");
            toast.success(Action + "任务完成！") //或其他 UI 更新
        });
        const splitAudioErr = EventsOn(TaskKey + ':error', (msg: string) => {
            setStatus("");
            toast.error(Action + "出错:" + msg) //或其他 UI 更新
        });
        // 記得在組件卸載時清除監聽（避免記憶體洩漏）
        return () => {
            splitAudioDone();
            splitAudioErr();
        };

    }, []);

    interface FormData {
        inputPath: string;
        lyricOutPath: string;
        unLyricOutPath: string;
        platform: number;
        force: boolean;
    }
    const [formData, setFormData] = useState<FormData>({
        inputPath: '',
        lyricOutPath: "",
        unLyricOutPath: "",
        platform: 1,
        force: true,
    });

    const toggleStatus = async (id: number) => {
        console.log("formData......", formData)
        if (formData.inputPath === "") {
            toast.error("目录不能为空");
            return
        }
        try {
            if (status === "active") {
                setStatus("");
                toast(Action + "已停止");
            } else if (status === "completed") {
                setStatus("");
            } else {
                setStatus("active");
                toast(Action + "已开始");
                EmbedLyric(formData.inputPath, formData.lyricOutPath, formData.unLyricOutPath, formData.platform, formData.force)
            }
        } catch (error) {
            console.error("Error toggling server status:", error);
            toast("An unexpected error occurred");
        }
    };

    async function selectInputFolder() {
        try {
            const path = await SelectDirectory();
            if (path) {
                console.log("選擇的資料夾：", path);
                // 填入 input、存 localStorage、傳給其他邏輯...
                if (path && path.trim()) {
                    setFormData((prev) => ({
                        ...prev,
                        inputPath: path,
                    }));
                }
            } else {
                console.log("使用者取消選擇");
            }
        } catch (err) {
            console.error("開啟資料夾選擇器失敗:", err);
        }
    }



    const handleInputChange = (e: ChangeEvent<HTMLInputElement>) => {
        setFormData((prev) => ({
            ...prev,
            inputPath: e.target.value,
        }));
    };
    const handleLyricOutputChange = (e: ChangeEvent<HTMLInputElement>) => {
        setFormData((prev) => ({
            ...prev,
            lyricOutPath: e.target.value,
        }));
    };
    async function selectLyricOutpuFolder() {
        try {
            const path = await SelectDirectory();
            if (path) {
                console.log("選擇的資料夾：", path);
                // 填入 input、存 localStorage、傳給其他邏輯...
                if (path && path.trim()) {
                    setFormData((prev) => ({
                        ...prev,
                        lyricOutPath: path,
                    }));
                }
            } else {
                console.log("使用者取消選擇");
            }
        } catch (err) {
            console.error("開啟資料夾選擇器失敗:", err);
        }
    }

    const handleUnLyricOutputChange = (e: ChangeEvent<HTMLInputElement>) => {
        setFormData((prev) => ({
            ...prev,
            unLyricOutPath: e.target.value,
        }));
    };
    async function selectUnLyricOutpuFolder() {
        try {
            const path = await SelectDirectory();
            if (path) {
                console.log("選擇的資料夾：", path);
                // 填入 input、存 localStorage、傳給其他邏輯...
                if (path && path.trim()) {
                    setFormData((prev) => ({
                        ...prev,
                        unLyricOutPath: path,
                    }));
                }
            } else {
                console.log("使用者取消選擇");
            }
        } catch (err) {
            console.error("開啟資料夾選擇器失敗:", err);
        }
    }


    const handlePlatformChange = (e: ChangeEvent<HTMLSelectElement>) => {
        setFormData((prev) => ({
            ...prev,
            platform: parseInt(e.target.value, 10),
        }));
    };
    const platformOptions = [
        { value: 1, label: 'QQ' },
        { value: 2, label: '网易云音乐' },
        { value: 3, label: '歌词网' },
    ];


    return (
        <Card
            className="p-6 hover:shadow-lg transition-shadow border border-border/50"
        >
            <div className="flex items-start justify-between">
                {/* Info */}
                <div className="flex-1">
                    <div className="flex items-center gap-3 mb-2">
                        <h3 className="text-lg font-semibold text-foreground">
                            在线嵌入歌词
                        </h3>
                    </div>
                    <p className="text-sm text-muted-foreground mb-3">
                        在线搜索歌词
                    </p>
                    <p className="text-sm text-muted-foreground mb-3">
                        支持格式:flac
                    </p>
                    <form className="space-y-5">

                        <div className="flex items-center gap-4">
                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                平台
                            </label>

                            <select
                                value={formData.platform}
                                onChange={handlePlatformChange}
                                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                            >
                                {platformOptions.map((option) => (
                                    <option key={option.value} value={option.value}
                                    >
                                        {option.label}
                                    </option>
                                ))}
                            </select>

                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                强制写入
                            </label>

                            <div className="flex items-center space-x-2">
                                <Switch
                                    id="force"
                                    checked={formData.force}
                                    onCheckedChange={(checked) =>
                                        setFormData(prev => ({ ...prev, force: checked }))
                                    }
                                />
                            </div>
                        </div>

                        <div className="flex items-center gap-4">
                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                音频目录
                            </label>
                            <input
                                type="text"
                                name="inputPath"
                                readOnly
                                value={formData.inputPath}
                                onChange={handleInputChange}
                                className="flex-1 px-4 py-2.5 border border-gray-300 rounded-lg bg-gray-50 focus:outline-none focus:ring-2 focus:ring-indigo-500"
                                required
                            />
                            <button
                                type="button"
                                onClick={selectInputFolder}
                                className="px-5 py-2.5 bg-indigo-600 text-white font-medium rounded-lg hover:bg-indigo-700 active:bg-indigo-800 transition-colors whitespace-nowrap"
                            >
                                浏览...
                            </button>
                        </div>

                        <div className="flex items-center gap-4">
                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                已嵌入歌词目录
                            </label>
                            <input
                                type="text"
                                name="inputPath"
                                readOnly
                                value={formData.lyricOutPath}
                                onChange={handleLyricOutputChange}
                                className="flex-1 px-4 py-2.5 border border-gray-300 rounded-lg bg-gray-50 focus:outline-none focus:ring-2 focus:ring-indigo-500"
                                required
                            />
                            <button
                                type="button"
                                onClick={selectLyricOutpuFolder}
                                className="px-5 py-2.5 bg-indigo-600 text-white font-medium rounded-lg hover:bg-indigo-700 active:bg-indigo-800 transition-colors whitespace-nowrap"
                            >
                                浏览...
                            </button>
                        </div>


                        <div className="flex items-center gap-4">
                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                未嵌入歌词目录
                            </label>
                            <input
                                type="text"
                                name="inputPath"
                                readOnly
                                value={formData.unLyricOutPath}
                                onChange={handleUnLyricOutputChange}
                                className="flex-1 px-4 py-2.5 border border-gray-300 rounded-lg bg-gray-50 focus:outline-none focus:ring-2 focus:ring-indigo-500"
                                required
                            />
                            <button
                                type="button"
                                onClick={selectUnLyricOutpuFolder}
                                className="px-5 py-2.5 bg-indigo-600 text-white font-medium rounded-lg hover:bg-indigo-700 active:bg-indigo-800 transition-colors whitespace-nowrap"
                            >
                                浏览...
                            </button>
                        </div>
                    </form>
                </div>
                {/* Actions */}
                <div className="flex items-center gap-2 ml-4">
                    <Button
                        variant="outline"
                        size="sm"
                        onClick={() => toggleStatus(123)}
                        className="flex items-center gap-1"
                    >
                        {status === "active" ? (
                            <>
                                <Square className="h-3 w-3" />
                                停止
                            </>
                        ) : (
                            <>
                                <Play className="h-3 w-3" />
                                开始
                            </>
                        )}
                    </Button>
                </div>
            </div>
        </Card>
    );
};

export default EmbedLyricCard;
