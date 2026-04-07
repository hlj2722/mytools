import Layout from "@/components/Layout";
import PageRouter from "@/components/PageRouter";
import { ThemeProvider } from "@/components/theme-provider";
import { Toaster } from "@/components/ui/sonner";
import { NavigationProvider } from "@/contexts/NavigationContext";
import { SettingsProvider } from "@/contexts/SettingsContext";

function App() {
  return (
    <ThemeProvider defaultTheme="system" storageKey="mockwails-theme">
      <SettingsProvider>
        <NavigationProvider>
          <Layout>
            <Toaster />
            <PageRouter />
          </Layout>
        </NavigationProvider>
      </SettingsProvider>
    </ThemeProvider>
  );
}

export default App;


// import { EventsOn } from '@wailsio/runtime';   // v3 写法
// 或 v2： window.runtime.EventsOn
import { EventsOn } from '../wailsjs/runtime/runtime.js'   // 路径依你项目生成的位置而定

EventsOn("backend-log", (log) => {
  const { level, message, time } = log;

  const prefix = `[Backend ${time}]`;

  switch (level.toLowerCase()) {
    case "error":
      console.error(`${prefix} ${message}`);
      break;
    case "warn":
      console.warn(`${prefix} ${message}`);
      break;
    case "debug":
      console.debug(`${prefix} ${message}`);
      break;
    default:
      console.log(`${prefix} ${message}`);
  }

  // 如果你有自定义日志面板，也可以 append 到 UI 里
  // addToLogPanel(log);
});