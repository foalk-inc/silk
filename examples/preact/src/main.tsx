import { render } from "preact";
import Counter from "./Counter";

render(<Counter title="udone + Preact: no bundle" items={["a", "b"]} />, document.getElementById("root")!);
