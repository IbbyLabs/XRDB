/** What a section shows until the page knows which one is open and has restored its state. */
export function SectionSkeleton() {
  return (
    <div className="sec-sk" role="status" aria-label="Loading">
      <span className="sk-block" style={{ width: '38%', height: 40 }} />
      <span className="sk-block" style={{ width: '72%', height: 14 }} />
      {[0, 1, 2].map(i => <span key={i} className="sk-block sk-card" />)}
    </div>
  );
}
