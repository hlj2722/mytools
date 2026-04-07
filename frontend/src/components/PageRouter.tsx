import { useNavigation } from "@/contexts/NavigationContext";
import CreateMock from "@/pages/CreateMock";
import ListMock from "@/pages/ListMock";
import Audio from "@/pages/Audio";
import Video from "@/pages/Video";
import TestPage from "@/pages/TestPage";
import ToolPage from "@/pages/ToolPage";
import RequestInspector from "@/pages/RequestInspector";
import Settings from "@/pages/Settings";
import type React from "react";

const PageRouter: React.FC = () => {
  const { currentPage } = useNavigation();

  switch (currentPage) {
    case "create-mock":
      return <CreateMock />;
    case "list-mock":
      return <ListMock />;
    case "request-inspector":
      return <RequestInspector />;
    case "settings":
      return <Settings />;
    //音视频
    case "audio":
      return <Audio />;
    case "video":
      return <Video />;
    case "tool-page":
      return <ToolPage />;
    case "test-page":
      return <TestPage />;
    default:
      return <CreateMock />;
  }
};

export default PageRouter;
