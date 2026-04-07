import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import DownloadVideoM3U8Card from "@/components/video/DownloadVideoM3U8Card";
import DownloadVideoMP4Card from "@/components/video/DownloadVideoMP4Card";
import DownloadVideoCard from "@/components/video/DownloadVideoCard";
import EmbedSrt2Mp4Card from "@/components/video/EmbedSrt2Mp4Card";
import VideoConvertCard from "@/components/video/VideoConvertCard";
import { Play, Search, Square, } from "lucide-react";
import type React from "react";
import { useEffect, useState, ChangeEvent } from "react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

const ListMock: React.FC = () => {
  useEffect(() => {

  }, []);



  return (
    <div className="w-full max-w-6xl mx-auto p-6">
      <Tabs defaultValue="DownloadVideo" >
        <TabsList>
          <TabsTrigger value="DownloadVideo">下载视频</TabsTrigger>
          <TabsTrigger value="DownloadVideoM3U8">下载m3u8视频</TabsTrigger>
          <TabsTrigger value="DownloadVideoMP4">下载mp4视频</TabsTrigger>
          <TabsTrigger value="EmbedSrt2Mp4">嵌入视频字幕</TabsTrigger>
          <TabsTrigger value="VideoConvert">视频格式转化</TabsTrigger>
        </TabsList>

        <TabsContent value="DownloadVideo">
          <DownloadVideoCard />
        </TabsContent>
        <TabsContent value="DownloadVideoM3U8">
          <DownloadVideoM3U8Card />
        </TabsContent>
        <TabsContent value="DownloadVideoMP4">
          <DownloadVideoMP4Card />
        </TabsContent>
        <TabsContent value="EmbedSrt2Mp4">
          <EmbedSrt2Mp4Card />
        </TabsContent>
        <TabsContent value="VideoConvert">
          <VideoConvertCard />
        </TabsContent>

      </Tabs>
    </div>
  );
};

export default ListMock;