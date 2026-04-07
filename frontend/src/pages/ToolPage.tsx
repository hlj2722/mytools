import GBK2UTF8Card from "@/components/tool/GBK2UTF8Card";
import RemoveRepetitionCard from "@/components/tool/RemoveRepetitionCard";
import Json2StructCard from "@/components/tool/Json2StructCard";
import RenameFileNameCard from "@/components/tool/RenameFileNameCard";
import type React from "react";
import { useEffect, useState, ChangeEvent } from "react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

const ToolPage: React.FC = () => {
  useEffect(() => {

  }, []);

  return (
    <div className="w-full max-w-6xl mx-auto p-6">
      <Tabs defaultValue="DownloadVideo" >
        <TabsList>
          <TabsTrigger value="DownloadVideo">GBK转UTF8</TabsTrigger>
          <TabsTrigger value="RemoveRepetition">文件去重</TabsTrigger>
          <TabsTrigger value="Json2Struct">生成struct</TabsTrigger>
          <TabsTrigger value="RenameFileName">文件重命名</TabsTrigger>
        </TabsList>

        <TabsContent value="DownloadVideo">
          <GBK2UTF8Card />
        </TabsContent>
        <TabsContent value="RemoveRepetition">
          <RemoveRepetitionCard />
        </TabsContent>
        <TabsContent value="Json2Struct">
          <Json2StructCard />
        </TabsContent>
        <TabsContent value="RenameFileName">
          <RenameFileNameCard />
        </TabsContent>

      </Tabs>
    </div>
  );
};

export default ToolPage;