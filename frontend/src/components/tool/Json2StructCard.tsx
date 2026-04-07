import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import AutoGrowTextarea from "@/components/ui/AutoGrowTextarea";
import { Play, Search, Square, } from "lucide-react";
import type React from "react";
import { useEffect, useState, ChangeEvent } from "react";
import { toast } from "sonner";
import { EventsOn } from '../../../wailsjs/runtime/runtime';  // 路徑依你的專案調整
import { SelectDirectory, Json2Struct } from '../../../wailsjs/go/main/App'; // 調整路徑根據你的專案
const Json2StructCard: React.FC = () => {
    const [status, setStatus] = useState("");
    const Action = "生成struct"
    const TaskKey = "json2struct_task"

    const [text, setText] = useState("");
    const [result, setResult] = useState("");


    useEffect(() => {
        // 監聽完成事件
        const videoDownloading = EventsOn(TaskKey + ':downloading', (msg: string) => {
            setStatus("");
            toast.success(Action + "正在下载") //或其他 UI 更新
        });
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
            videoDownloading();
            splitAudioDone();
            splitAudioErr();
        };

    }, []);



    const toggleStatus = async (id: number) => {
        if (text === "") {
            toast.error("数据不能为空");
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
                const user = await Json2Struct(text)
                console.log("user....", user)


                setResult(user)


            }
        } catch (error) {
            console.error("Error toggling server status:", error);
            toast("An unexpected error occurred");
        }
    };




    return (
        <Card
            className="p-6 hover:shadow-lg transition-shadow border border-border/50"
        >
            <div className="flex items-start justify-between">
                {/* Info */}
                <div className="flex-1">
                    <div className="flex items-center gap-3 mb-2">
                        <h3 className="text-lg font-semibold text-foreground">
                            生成struct
                        </h3>
                    </div>
                    <form className="space-y-5">
                        <div className="flex items-center gap-4">
                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                输入目录
                            </label>
                            <AutoGrowTextarea
                                // value={text}
                                // onChange={setText}

                                value={text}
                                onChange={setText}


                                placeholder="写点什么吧..."
                                maxLength={1000}
                            />
                        </div>

                        <div className="flex items-center gap-4">
                            <label htmlFor="username" className="w-32 text-right font-medium text-gray-700 shrink-0">
                                输出目录
                            </label>
                            <AutoGrowTextarea
                                value={result}
                                onChange={setResult}
                                placeholder="写点什么吧..."
                                maxLength={1000}
                            />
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
            </div >
        </Card >
    );
};

export default Json2StructCard;
