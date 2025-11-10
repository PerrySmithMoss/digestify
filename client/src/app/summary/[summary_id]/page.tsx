import { SummaryProgress } from "@/components/summary-progress";

interface SummaryPageProps {
  params: Promise<{ summary_id: string }>;
}

export default async function SummaryPage({ params }: SummaryPageProps) {
  const { summary_id } = await params;

  const res = await fetch(
    `${process.env.API_URL}/api/v1/summaries/${summary_id}`,
    {
      cache: "no-store",
    }
  );

  console.log("res: ", res);

  const initialData = res.ok ? await res.json() : null;

  console.log("initialData: ", initialData);

  return (
    <div className="container mx-auto py-12">
      <SummaryProgress summaryId={summary_id} initialData={initialData} />
    </div>
  );
}
