import { calvin } from "./calvin";
import { common } from "./common";
import { daud } from "./daud";
import { edgard } from "./edgard";
import { wenzel } from "./wenzel";
import { yeri } from "./yeri";

export const EN: Record<string, string> = { ...common, ...daud, ...yeri, ...wenzel, ...edgard, ...calvin };
