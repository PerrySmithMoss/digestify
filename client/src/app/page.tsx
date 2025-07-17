import { Card, CardContent } from "@/components/ui/card";
import { UploadMediaForm } from "@/components/upload-media-form";

// brand colours?
// Blue, green, purple
// background:linear-gradient(to top right, rgb(219, 234, 254), rgb(147, 197, 253), rgb(59, 130, 246))
// red and orange
// background:linear-gradient(to top right, rgb(251, 146, 60), rgb(251, 113, 133))
// background:linear-gradient(to top right, rgb(251, 113, 133), rgb(253, 186, 116))

export default function Home() {
  return (
    <div className="h-screen bg-gradient-to-br from-purple-500 via-indigo-600 to-purple-700 flex items-center justify-center px-4 py-12 relative overflow-hidden">
      {/* <div
      style={{
        background:
          "linear-gradient(to top right, rgb(219, 234, 254), rgb(147, 197, 253), rgb(59, 130, 246))",
      }}
      className="h-screen flex items-center justify-center px-4 py-12 relative overflow-hidden"
    > */}
      <div className="absolute inset-0 overflow-hidden">
        <div className="absolute top-1/4 left-1/4 w-96 h-96 bg-white/10 rounded-full blur-3xl animate-pulse"></div>
        <div className="absolute bottom-1/4 right-1/4 w-96 h-96 bg-purple-300/10 rounded-full blur-3xl animate-pulse delay-1000"></div>
        <div className="absolute top-1/2 left-1/2 transform -translate-x-1/2 -translate-y-1/2 w-96 h-96 bg-indigo-300/10 rounded-full blur-3xl animate-pulse delay-2000"></div>
      </div>

      <Card className="w-full max-w-4xl bg-white shadow-2xl border-0 relative z-10 mx-2 sm:mx-4">
        <CardContent className="p-12">
          <div className="text-center mb-12">
            <h1 className="text-5xl font-bold bg-gradient-to-r from-purple-600 to-indigo-600 bg-clip-text pb-4 text-transparent">
              Digestify
            </h1>
            <h2 className="text-2xl font-semibold text-slate-800 mb-3">
              Summarise Audio & Video to Text Instantly
            </h2>
            <p className="text-slate-600 max-w-2xl mx-auto leading-relaxed">
              Instantly transform video and audio content into clear, concise
              summaries. Just paste a link or drop a file - we&apos;ll handle
              the rest.
            </p>
          </div>

          <div className="mb-12">
            <UploadMediaForm />
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
