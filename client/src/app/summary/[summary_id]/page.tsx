import { SummaryProgress } from "@/components/summary-progress";

interface SummaryPageProps {
  params: { summary_id: string };
}

export default async function SummaryPage({ params }: SummaryPageProps) {
  const { summary_id } = params;

  const res = await fetch(
    `${process.env.API_URL}/api/v1/summaries/${summary_id}`,
    {
      cache: "no-store",
    }
  );

  const initialData = res.ok ? await res.json() : null;

  return (
    <div className="container mx-auto py-12">
      <SummaryProgress summaryId={summary_id} initialData={initialData} />
    </div>
  );
}
