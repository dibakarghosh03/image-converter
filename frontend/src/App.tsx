import ImageConverter from "./components/ImageConverter";
import { ThemeProvider } from "./components/theme-provider";
import { Toaster } from "./components/ui/sonner";
import DotGrid from "./components/DotGrid";

function App() {
  return (
    <ThemeProvider defaultTheme="dark" storageKey="vite-ui-theme">
      <DotGrid
        dotSize={5}
        gap={15}
        baseColor="#32234D"
        activeColor="#5227FF"
        proximity={120}
        shockRadius={250}
        shockStrength={5}
        resistance={750}
        returnDuration={1.5}
        className="h-screen w-screen"
      />
      <ImageConverter />
      <Toaster position="top-right" richColors />
    </ThemeProvider>
  );
}

export default App;
