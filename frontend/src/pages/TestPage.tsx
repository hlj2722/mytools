import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import DownloadVideoM3U8Card from "@/components/video/DownloadVideoM3U8Card";
import DownloadVideoMP4Card from "@/components/video/DownloadVideoMP4Card";
import DownloadVideoCard from "@/components/video/DownloadVideoCard";
import EmbedSrt2Mp4Card from "@/components/video/EmbedSrt2Mp4Card";
import ItemList from "@/components/ItemList/ItemList";
import { Play, Search, Square, } from "lucide-react";
import type React from "react";
import { useEffect, useState, ChangeEvent } from "react";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";

const ListMock: React.FC = () => {
  useEffect(() => {

  }, []);



  return (
    <div >
      <ItemList />
    </div>
  );
};

export default ListMock;