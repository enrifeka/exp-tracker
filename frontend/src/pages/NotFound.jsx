import { Link } from "react-router-dom";

export default function NotFound() {
  return (
    <div className="empty">
      <p>Faqja nuk u gjet.</p>
      <p><Link className="btn" to="/">Kthehu te Paneli</Link></p>
    </div>
  );
}
