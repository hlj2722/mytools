import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Play, Search, Square, } from "lucide-react";
import type React from "react";
import { useEffect, useState, ChangeEvent } from "react";
import { CreateServer, MerageAudio } from "../../../wailsjs/go/main/App";
import { toast } from "sonner";
import { FormEvent } from 'react';
import { EventsOn } from '../../../wailsjs/runtime/runtime';  // 路徑依你的專案調整
import { SelectDirectory } from '../../../wailsjs/go/main/App'; // 調整路徑根據你的專案

const MerageAudioCard: React.FC = () => {
    const [status, setStatus] = useState("");
    const Action = "合并音频"
    const TaskKey = "merage_audio_task"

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
        album: string;
        ext: string;
        inputPath: string;
        outputPath: string;
    }
    const toggleStatus = async (id: number) => {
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
            }
            else {
                setStatus("active");
                toast(Action + "已开始");
                MerageAudio(formData.album, formData.ext, formData.inputPath, formData.outputPath)
            }
        } catch (error) {
            console.error("Error toggling server status:", error);
            toast("An unexpected error occurred");
        }
    };


    const [formData, setFormData] = useState<FormData>({
        album: "经典专辑",
        ext: '.flac',
        inputPath: '',
        outputPath: '',
    });

    const handleAlbumChange = (e: ChangeEvent<HTMLInputElement>) => {
        setFormData((prev) => ({
            ...prev,
            album: e.target.value,
        }));
    };

    const handleExtChange = (e: ChangeEvent<HTMLSelectElement>) => {
        setFormData((prev) => ({
            ...prev,
            ext: e.target.value,
        }));
    };
    const handleOutputChange = (e: ChangeEvent<HTMLInputElement>) => {
        setFormData((prev) => ({
            ...prev,
            outputPath: e.target.value,
        }));
    };


    async function pickFolder() {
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
    async function selectOutpuFolder() {
        try {
            const path = await SelectDirectory();
            if (path) {
                console.log("選擇的資料夾：", path);
                // 填入 input、存 localStorage、傳給其他邏輯...
                if (path && path.trim()) {
                    setFormData((prev) => ({
                        ...prev,
                        outputPath: path,
                    }));
                }
            } else {
                console.log("使用者取消選擇");
            }
        } catch (err) {
            console.error("開啟資料夾選擇器失敗:", err);
        }
    }


    const handleChange = (
        e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>
    ) => {
        const { name, value } = e.target;
        setFormData((prev) => ({
            ...prev,
            [name]: name === 'age' ? (value === '' ? '' : Number(value)) : value,
        }));
    };
    const extOptions = [
        { value: '', label: '请选择扩展名' },
        { value: '.flac', label: 'flac' },
        { value: '.wav', label: 'wav' },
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
                            合并音频【wav|flac】
                        </h3>
                    </div>

                    <form className="space-y-5">
                        <div className="flex items-center gap-4">
                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                专辑名称
                            </label>
                            <input
                                type="text"
                                placeholder="请输入文字..."
                                value={formData.album}
                                onChange={handleAlbumChange}
                                className="flex-1 px-4 py-2.5 border border-gray-300 rounded-lg  focus:ring-2 focus:ring-indigo-500"
                                required
                            />
                        </div>



                        <div className="flex items-center gap-4">
                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                输入目录
                            </label>
                            <input
                                type="text"
                                name="inputPath"
                                readOnly
                                value={formData.inputPath}
                                onChange={handleChange}
                                className="flex-1 px-4 py-2.5 border border-gray-300 rounded-lg bg-gray-50 focus:outline-none focus:ring-2 focus:ring-indigo-500"
                                required
                            />
                            <button
                                type="button"
                                onClick={pickFolder}
                                className="px-5 py-2.5 bg-indigo-600 text-white font-medium rounded-lg hover:bg-indigo-700 active:bg-indigo-800 transition-colors whitespace-nowrap"
                            >
                                浏览...
                            </button>
                        </div>

                        <div className="flex items-center gap-4">
                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                输出目录
                            </label>
                            <input
                                type="text"
                                name="outputPath"
                                readOnly
                                value={formData.outputPath}
                                onChange={handleOutputChange}
                                className="flex-1 px-4 py-2.5 border border-gray-300 rounded-lg bg-gray-50 focus:outline-none focus:ring-2 focus:ring-indigo-500"
                                required
                            />
                            <button
                                type="button"
                                onClick={selectOutpuFolder}
                                className="px-5 py-2.5 bg-indigo-600 text-white font-medium rounded-lg hover:bg-indigo-700 active:bg-indigo-800 transition-colors whitespace-nowrap"
                            >
                                浏览...
                            </button>
                        </div>
                        <div className="flex items-center gap-4">
                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                输出扩展名
                            </label>

                            <select
                                value={formData.ext}
                                onChange={handleExtChange}
                                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                            >
                                {extOptions.map((option) => (
                                    <option key={option.value} value={option.value}
                                    >
                                        {option.label}
                                    </option>
                                ))}
                            </select>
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

export default MerageAudioCard;
