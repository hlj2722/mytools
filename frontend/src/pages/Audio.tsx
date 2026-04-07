import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import AudioSplitCard from "@/components/audio/AudioSplitCard";
import MerageAudioCard from "@/components/audio/MerageAudio";
import AudioConvertCard from "@/components/audio/AudioConvertCard";
import MetadataModifyCard from "@/components/audio/MetadataModifyCard";
import FilenameModifyCard from "@/components/audio/FilenameModifyCard";
import EmbedLyricCard from "@/components/audio/EmbedLyricCard";
import EmbedFileLyricCard from "@/components/audio/EmbedFileLyricCard";
import CheckEmbedLyricCard from "@/components/audio/CheckEmbedLyricCard";
import OnlineMetadataModifyCard from "@/components/audio/OnlineMetadataModifyCard";
import ExportLyricCard from "@/components/audio/ExportLyricCard";
import { Gpu, Play, Search, Square, } from "lucide-react";
import type React from "react";
import { useEffect, useState, ChangeEvent } from "react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

const ListMock: React.FC = () => {
  const [searchTerm, setSearchTerm] = useState("");
  useEffect(() => {

  }, []);



  return (
    <div className="w-full max-w-6xl mx-auto p-6">
      <Tabs defaultValue="AudioSplit" >

        <TabsList>
          <TabsTrigger value="AudioSplit">分割音频</TabsTrigger>
          <TabsTrigger value="MerageAudio">合并音频</TabsTrigger>
          <TabsTrigger value="AudioConvert">格式转化</TabsTrigger>
          <TabsTrigger value="MetadataModify">修改数据</TabsTrigger>
          <TabsTrigger value="EmbedLyric">嵌入歌词</TabsTrigger>
          <TabsTrigger value="ExportLyric">导出歌词</TabsTrigger>
          <TabsTrigger value="CheckEmbedLyric">检查音频歌词</TabsTrigger>
        </TabsList>

        <TabsContent value="AudioSplit">
          <AudioSplitCard />
        </TabsContent>
        <TabsContent value="MerageAudio">
          <MerageAudioCard />
        </TabsContent>
        <TabsContent value="AudioConvert">
          <AudioConvertCard />
        </TabsContent>
        <TabsContent value="MetadataModify">
          <MetadataModifyCard />
          <div className="my-6" />
          <FilenameModifyCard />
          <div className="my-6" />

          <OnlineMetadataModifyCard />

        </TabsContent>

        <TabsContent value="EmbedLyric">
          <EmbedLyricCard />
          <div className="my-6" />
          <EmbedFileLyricCard />
        </TabsContent>
        <TabsContent value="ExportLyric">
          <ExportLyricCard />
        </TabsContent>
        <TabsContent value="CheckEmbedLyric">
          <CheckEmbedLyricCard />
        </TabsContent>
      </Tabs>


    </div>
  );
};

export default ListMock;
