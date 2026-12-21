import Link from "next/link";
import { OpenErrands } from "@/components/OpenErrands";
import { CategoryList } from "@/components/CategoryList";

const steps = [
  { title: "Text what you need", body: "Write it the way you'd tell a friend. Errandly turns it into a clear task." },
  { title: "A local student takes it", body: "Verified runners near the place see your errand and accept it." },
  { title: "Follow it live", body: "See each step as it happens, from accepted to on the way to done." },
  { title: "Pay when it's done", body: "Your payment is held and released to the runner only after you confirm." },
];

export default function Home() {
  return (
    <div className="space-y-20">
      <section className="grid items-center gap-10 md:grid-cols-[1.1fr_1fr]">
        <div>
          <h1 className="text-5xl font-extrabold text-ink sm:text-6xl">Get it done in a city you&apos;re not in.</h1>
          <p className="mt-5 max-w-md text-lg text-muted">
            Meet your parents at the airport, submit papers at a government office, check a flat before you rent it.
            A verified student who lives there does it for you, and earns from it.
          </p>
          <div className="mt-8 flex flex-wrap gap-3">
            <Link href="/tasks/new" className="rounded-md bg-ink px-5 py-3 font-bold text-white hover:bg-ink/90">
              Post an errand
            </Link>
            <Link
              href="/runner"
              className="rounded-md border-2 border-ink px-5 py-3 font-bold text-ink hover:bg-ink-soft"
            >
              Find errands near you
            </Link>
          </div>
        </div>

        {/* The product in one picture: a plain message becomes a structured errand. */}
        <figure aria-label="Example: a message turned into an errand" className="space-y-3">
          <div className="ml-auto max-w-sm rounded-2xl rounded-br-sm bg-ink px-4 py-3 text-white">
            My parents land at Pune airport on the 28th at 6:40 am, flight 6E 512. Dad uses a walking stick. Can
            someone meet them and get them a cab?
          </div>
          <div className="rounded-xl border border-line bg-white p-5">
            <p className="text-sm text-muted">Errandly understood</p>
            <dl className="mt-3 grid grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-[15px]">
              <dt className="text-muted">Errand</dt>
              <dd className="font-bold">Elder assistance</dd>
              <dt className="text-muted">Meet at</dt>
              <dd className="font-bold">Pune airport arrivals, 28 Dec, 6:40 am</dd>
              <dt className="text-muted">Flight</dt>
              <dd className="font-bold">6E 512</dd>
              <dt className="text-muted">Mobility</dt>
              <dd className="font-bold">Walking stick</dd>
              <dt className="text-muted">Runner</dt>
              <dd className="font-bold">Background-verified only</dd>
              <dt className="text-muted">Still need</dt>
              <dd className="font-bold text-ink">An emergency contact number</dd>
            </dl>
          </div>
        </figure>
      </section>

      <section>
        <h2 className="text-3xl font-bold">What a runner can do for you</h2>
        <CategoryList />
      </section>

      <section>
        <h2 className="text-3xl font-bold">How it works</h2>
        <ol className="mt-8 grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
          {steps.map((s, i) => (
            <li key={s.title} className="border-t-4 border-ink pt-4">
              <span className="font-display text-3xl font-extrabold text-marigold">{i + 1}</span>
              <h3 className="mt-2 text-lg font-bold">{s.title}</h3>
              <p className="mt-1 text-[15px] text-muted">{s.body}</p>
            </li>
          ))}
        </ol>
      </section>

      <section>
        <div className="flex items-end justify-between gap-4">
          <h2 className="text-3xl font-bold">Open errands</h2>
          <Link href="/tasks" className="font-bold text-ink underline-offset-4 hover:underline">
            See all errands
          </Link>
        </div>
        <OpenErrands />
      </section>
    </div>
  );
}
