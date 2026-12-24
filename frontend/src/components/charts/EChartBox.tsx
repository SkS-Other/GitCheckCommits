import { useEffect, useRef } from "react";
import { init, use, type ECharts } from "echarts/core";
import { BarChart, LineChart } from "echarts/charts";
import { DataZoomSliderComponent, GridComponent, LegendComponent, TooltipComponent } from "echarts/components";
import { CanvasRenderer } from "echarts/renderers";
import type { EChartsOption } from "echarts";

use([BarChart, LineChart, GridComponent, TooltipComponent, DataZoomSliderComponent, LegendComponent, CanvasRenderer]);

interface EChartBoxProps {
  option: EChartsOption;
  className?: string;
  onDataZoom?: (startPercent: number, endPercent: number) => void;
  onInstance?: (inst: ECharts | null) => void;
  onClick?: (params: unknown) => void;
}

export function EChartBox({ option, className = "w-full h-64", onDataZoom, onInstance, onClick }: EChartBoxProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const instanceRef = useRef<ECharts | null>(null);
  const zoomCbRef = useRef(onDataZoom);
  zoomCbRef.current = onDataZoom;
  const instanceCbRef = useRef(onInstance);
  instanceCbRef.current = onInstance;
  const clickCbRef = useRef(onClick);
  clickCbRef.current = onClick;

  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;
    const chart = init(el, undefined, { renderer: "canvas" });
    instanceRef.current = chart;
    instanceCbRef.current?.(chart);

    const handleZoom = (evt: unknown) => {
      const e = evt as { start?: number; end?: number; batch?: Array<{ start: number; end: number }> };
      const start = e.batch?.[0]?.start ?? e.start;
      const end = e.batch?.[0]?.end ?? e.end;
      if (typeof start === "number" && typeof end === "number") {
        zoomCbRef.current?.(start, end);
      }
    };
    const handleClick = (params: unknown) => {
      clickCbRef.current?.(params);
    };
    chart.on("datazoom", handleZoom);
    chart.on("click", handleClick);

    const ro = new ResizeObserver(() => chart.resize());
    ro.observe(el);

    return () => {
      ro.disconnect();
      chart.off("datazoom", handleZoom);
      chart.off("click", handleClick);
      chart.dispose();
      instanceRef.current = null;
      instanceCbRef.current?.(null);
    };
  }, []);

  useEffect(() => {
    instanceRef.current?.setOption(option, { notMerge: true });
  }, [option]);

  return <div ref={containerRef} className={className} />;
}
