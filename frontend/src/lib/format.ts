import type { Category, Status } from "./api";

export const STATUS_FLOW: Status[] = ["posted", "accepted", "in_progress", "proof_uploaded", "completed"];

export const statusLabel: Record<Status, string> = {
  posted: "Waiting for a runner",
  accepted: "Runner assigned",
  in_progress: "On the way",
  proof_uploaded: "Proof sent",
  completed: "Done",
  cancelled: "Cancelled",
};

export const statusTone: Record<Status, string> = {
  posted: "bg-ink-soft text-ink",
  accepted: "bg-marigold/25 text-slate",
  in_progress: "bg-marigold/25 text-slate",
  proof_uploaded: "bg-marigold/25 text-slate",
  completed: "bg-leaf/15 text-leaf",
  cancelled: "bg-chili/10 text-chili",
};

export const tierName: Record<Category["min_trust_tier"], string> = {
  0: "Any verified runner",
  1: "ID-verified runners",
  2: "Background-verified runners",
};

export const runnerTierName: Record<Category["min_trust_tier"], string> = {
  0: "Basic",
  1: "ID verified",
  2: "Background verified",
};

export const proofName: Record<Category["proof_type"], string> = {
  photo: "a photo",
  receipt: "a photo of the receipt",
  video: "a video",
};

export const rupees = (paise: number) =>
  new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR", maximumFractionDigits: 0 }).format(paise / 100);

export const when = (iso: string | null) =>
  iso
    ? new Intl.DateTimeFormat("en-IN", { day: "numeric", month: "short", hour: "numeric", minute: "2-digit" }).format(
        new Date(iso),
      )
    : "Any time";

export const distance = (m?: number) => (m === undefined ? "" : m < 1000 ? `${Math.round(m)} m away` : `${(m / 1000).toFixed(1)} km away`);

// Named spots so the demo works without a map picker yet.
// Keep in sync with backend/internal/areas/areas.go (the AI assistant picks from that list).
export const AREAS: { label: string; city: string; lat: number; lng: number }[] = [
  { label: "Koregaon Park, Pune", city: "Pune", lat: 18.5362, lng: 73.8936 },
  { label: "Shivajinagar, Pune", city: "Pune", lat: 18.5308, lng: 73.8475 },
  { label: "Baner, Pune", city: "Pune", lat: 18.559, lng: 73.7868 },
  { label: "Pune Airport, Lohegaon", city: "Pune", lat: 18.5822, lng: 73.9197 },
  { label: "Pune Railway Station", city: "Pune", lat: 18.5289, lng: 73.8744 },
  { label: "Indiranagar, Bengaluru", city: "Bengaluru", lat: 12.9784, lng: 77.6408 },
  { label: "Koramangala, Bengaluru", city: "Bengaluru", lat: 12.9352, lng: 77.6245 },
  { label: "Shantinagar, Bengaluru", city: "Bengaluru", lat: 12.9569, lng: 77.5997 },
  { label: "Majestic (KSR Station), Bengaluru", city: "Bengaluru", lat: 12.9767, lng: 77.5713 },
  { label: "Kempegowda Airport, Bengaluru", city: "Bengaluru", lat: 13.1986, lng: 77.7066 },
  { label: "Banjara Hills, Hyderabad", city: "Hyderabad", lat: 17.4126, lng: 78.4482 },
];
