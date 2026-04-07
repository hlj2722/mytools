import { ModeToggle } from "@/components/mode-toggle";
import { useNavigation } from "@/contexts/NavigationContext";
import { ChevronDown, ChevronLeft, List, Search, Server, Settings, AudioLines } from "lucide-react";
import type React from "react";
import { useState } from "react";
import Logo from "../assets/images/logo-universal.png";
import { cn } from "@/lib/utils";

interface SidebarProps {
  isCollapsed: boolean;
  toggleSidebar: () => void;
}

interface NavItem {
  id: string;
  icon: React.ElementType;
  label: string;
  children?: NavSubItem[];
}

interface NavSubItem {
  id: string;
  label: string;
}

const Sidebar: React.FC<SidebarProps> = ({ isCollapsed, toggleSidebar }) => {
  const { currentPage, setCurrentPage } = useNavigation();
  const [expandedItems, setExpandedItems] = useState<Set<string>>(new Set(["create-mock"]));

  const navItems: NavItem[] = [
    {
      id: "audio",
      icon: AudioLines,
      label: "音视频",
      children: [
        { id: "audio", label: "音频" },
        { id: "video", label: "视频" },
      ],
    },
    {
      id: "tool-page",
      icon: Server,
      label: "工具",
    },
    // {
    //   id: "create-mock",
    //   icon: Server,
    //   label: "Create Mock",
    // },
    // {
    //   id: "list-mock",
    //   icon: List,
    //   label: "Mocks List",
    //   children: [
    //     { id: "list-mock", label: "All Mocks" },
    //     { id: "list-mock-mine", label: "My Mocks" },
    //     { id: "list-mock-archived", label: "Archived" },
    //   ],
    // },
    // {
    //   id: "request-inspector",
    //   icon: Search,
    //   label: "Request Inspector",
    //   children: [
    //     { id: "request-inspector", label: "Live Traffic" },
    //     { id: "inspector-history", label: "History" },
    //   ],
    // },
    // {
    //   id: "settings",
    //   icon: Settings,
    //   label: "Settings",
    //   children: [
    //     { id: "settings", label: "General" },
    //     { id: "settings-proxy", label: "Proxy" },
    //     { id: "settings-cert", label: "Certificates" },
    //     { id: "settings-about", label: "About" },
    //   ],
    // },

    // {
    //   id: "test-page",
    //   icon: Server,
    //   label: "测试页",
    // },
  ];

  const toggleExpand = (id: string) => {
    setExpandedItems((prev) => {
      const next = new Set(prev);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return next;
    });
  };

  const handleItemClick = (id: string) => {
    setCurrentPage(id as any);
    // 如果有子項目，也可以選擇預設展開或不展開
  };

  return (
    <div className="flex h-screen fixed">
      <aside
        className={cn(
          "bg-background text-foreground shadow-xl flex flex-col border-r border-border transition-all duration-300 ease-in-out",
          isCollapsed ? "w-20" : "w-64"
        )}
      >
        {/* Logo & App Name */}
        <div className="flex items-center mx-auto gap-3 p-3 border-b border-border h-[4rem]">
          <img src={Logo} alt="MockWAILS Logo" className="w-10 h-10 rounded shadow" />
          <span
            className={cn(
              "text-xl font-extrabold tracking-tight transition-opacity duration-300 whitespace-nowrap",
              isCollapsed && "opacity-0 w-0"
            )}
          >
            <span className="text-primary">常用工具</span>
          </span>
        </div>

        {/* Nav */}
        <nav className="flex-1 p-3 space-y-1 overflow-y-auto">
          {navItems.map((item) => {
            const isActive = currentPage === item.id ||
              item.children?.some(child => currentPage === child.id);
            const isExpanded = expandedItems.has(item.id);

            return (
              <div key={item.id}>
                <button
                  type="button"
                  onClick={() => {
                    if (item.children) {
                      toggleExpand(item.id);
                    }
                    handleItemClick(item.id);
                  }}
                  className={cn(
                    "w-full flex items-center gap-3 p-3 rounded-lg font-medium transition-all duration-200 group",
                    isActive
                      ? "bg-primary/10 text-primary"
                      : "text-muted-foreground hover:bg-accent hover:text-accent-foreground",
                    isCollapsed && "justify-center px-4"
                  )}
                >
                  <item.icon size={20} className="shrink-0" />
                  {!isCollapsed && (
                    <>
                      <span className="flex-1 text-left">{item.label}</span>
                      {item.children && (
                        <ChevronDown
                          size={18}
                          className={cn(
                            "transition-transform duration-200",
                            isExpanded && "rotate-180"
                          )}
                        />
                      )}
                    </>
                  )}
                </button>

                {/* 子選單 */}
                {item.children && isExpanded && !isCollapsed && (
                  <div className="ml-9 mt-1 space-y-1 pb-1">
                    {item.children.map((child) => (
                      <button
                        key={child.id}
                        type="button"
                        onClick={() => handleItemClick(child.id)}
                        className={cn(
                          "w-full flex items-center gap-2 p-2.5 rounded-md text-sm transition-colors",
                          currentPage === child.id
                            ? "bg-primary/15 text-primary font-medium"
                            : "text-muted-foreground hover:bg-accent/70 hover:text-accent-foreground"
                        )}
                      >
                        <span className="truncate">{child.label}</span>
                      </button>
                    ))}
                  </div>
                )}
              </div>
            );
          })}
        </nav>

        {/* Footer */}
        <div className="p-4 border-t border-border flex items-center justify-between">
          <button
            onClick={toggleSidebar}
            className={cn(
              "p-2 rounded-lg hover:bg-accent transition-colors",
              isCollapsed && "mx-auto"
            )}
          >
            <ChevronLeft
              size={20}
              className={cn(
                "transition-transform duration-300",
                isCollapsed && "rotate-180"
              )}
            />
          </button>

          {!isCollapsed && <ModeToggle />}
        </div>
      </aside>
    </div>
  );
};

export default Sidebar;