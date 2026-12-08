/*
   Licensed to the Apache Software Foundation (ASF) under one or more
   contributor license agreements.  See the NOTICE file distributed with
   this work for additional information regarding copyright ownership.
   The ASF licenses this file to You under the Apache License, Version 2.0
   (the "License"); you may not use this file except in compliance with
   the License.  You may obtain a copy of the License at

       http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/
$(document).ready(function() {

    $(".click-title").mouseenter( function(    e){
        e.preventDefault();
        this.style.cursor="pointer";
    });
    $(".click-title").mousedown( function(event){
        event.preventDefault();
    });

    // Ugly code while this script is shared among several pages
    try{
        refreshHitsPerSecond(true);
    } catch(e){}
    try{
        refreshResponseTimeOverTime(true);
    } catch(e){}
    try{
        refreshResponseTimePercentiles();
    } catch(e){}
});


var responseTimePercentilesInfos = {
        data: {"result": {"minY": 0.0, "minX": 0.0, "maxY": 432.0, "series": [{"data": [[0.0, 0.0], [0.1, 0.0], [0.2, 0.0], [0.3, 0.0], [0.4, 0.0], [0.5, 0.0], [0.6, 0.0], [0.7, 1.0], [0.8, 1.0], [0.9, 1.0], [1.0, 1.0], [1.1, 1.0], [1.2, 1.0], [1.3, 1.0], [1.4, 1.0], [1.5, 1.0], [1.6, 1.0], [1.7, 1.0], [1.8, 1.0], [1.9, 1.0], [2.0, 1.0], [2.1, 1.0], [2.2, 1.0], [2.3, 1.0], [2.4, 1.0], [2.5, 1.0], [2.6, 1.0], [2.7, 1.0], [2.8, 1.0], [2.9, 1.0], [3.0, 1.0], [3.1, 1.0], [3.2, 1.0], [3.3, 1.0], [3.4, 1.0], [3.5, 1.0], [3.6, 1.0], [3.7, 1.0], [3.8, 1.0], [3.9, 1.0], [4.0, 1.0], [4.1, 1.0], [4.2, 1.0], [4.3, 1.0], [4.4, 1.0], [4.5, 1.0], [4.6, 1.0], [4.7, 1.0], [4.8, 1.0], [4.9, 1.0], [5.0, 1.0], [5.1, 1.0], [5.2, 1.0], [5.3, 1.0], [5.4, 1.0], [5.5, 1.0], [5.6, 1.0], [5.7, 1.0], [5.8, 1.0], [5.9, 1.0], [6.0, 1.0], [6.1, 1.0], [6.2, 1.0], [6.3, 1.0], [6.4, 1.0], [6.5, 1.0], [6.6, 1.0], [6.7, 1.0], [6.8, 1.0], [6.9, 1.0], [7.0, 1.0], [7.1, 1.0], [7.2, 1.0], [7.3, 1.0], [7.4, 1.0], [7.5, 1.0], [7.6, 1.0], [7.7, 1.0], [7.8, 1.0], [7.9, 1.0], [8.0, 1.0], [8.1, 1.0], [8.2, 1.0], [8.3, 1.0], [8.4, 1.0], [8.5, 1.0], [8.6, 1.0], [8.7, 1.0], [8.8, 1.0], [8.9, 1.0], [9.0, 1.0], [9.1, 1.0], [9.2, 1.0], [9.3, 1.0], [9.4, 1.0], [9.5, 1.0], [9.6, 1.0], [9.7, 1.0], [9.8, 1.0], [9.9, 1.0], [10.0, 1.0], [10.1, 1.0], [10.2, 1.0], [10.3, 1.0], [10.4, 1.0], [10.5, 1.0], [10.6, 1.0], [10.7, 1.0], [10.8, 1.0], [10.9, 1.0], [11.0, 1.0], [11.1, 1.0], [11.2, 1.0], [11.3, 1.0], [11.4, 1.0], [11.5, 1.0], [11.6, 1.0], [11.7, 1.0], [11.8, 1.0], [11.9, 1.0], [12.0, 1.0], [12.1, 1.0], [12.2, 1.0], [12.3, 1.0], [12.4, 1.0], [12.5, 1.0], [12.6, 1.0], [12.7, 1.0], [12.8, 1.0], [12.9, 1.0], [13.0, 1.0], [13.1, 1.0], [13.2, 1.0], [13.3, 1.0], [13.4, 1.0], [13.5, 1.0], [13.6, 1.0], [13.7, 1.0], [13.8, 1.0], [13.9, 1.0], [14.0, 1.0], [14.1, 1.0], [14.2, 1.0], [14.3, 1.0], [14.4, 1.0], [14.5, 1.0], [14.6, 1.0], [14.7, 1.0], [14.8, 1.0], [14.9, 1.0], [15.0, 1.0], [15.1, 1.0], [15.2, 1.0], [15.3, 1.0], [15.4, 1.0], [15.5, 1.0], [15.6, 1.0], [15.7, 1.0], [15.8, 1.0], [15.9, 1.0], [16.0, 1.0], [16.1, 1.0], [16.2, 1.0], [16.3, 1.0], [16.4, 1.0], [16.5, 1.0], [16.6, 1.0], [16.7, 1.0], [16.8, 1.0], [16.9, 1.0], [17.0, 1.0], [17.1, 1.0], [17.2, 1.0], [17.3, 1.0], [17.4, 1.0], [17.5, 1.0], [17.6, 1.0], [17.7, 1.0], [17.8, 1.0], [17.9, 1.0], [18.0, 1.0], [18.1, 1.0], [18.2, 1.0], [18.3, 1.0], [18.4, 1.0], [18.5, 1.0], [18.6, 1.0], [18.7, 1.0], [18.8, 1.0], [18.9, 1.0], [19.0, 1.0], [19.1, 1.0], [19.2, 1.0], [19.3, 1.0], [19.4, 1.0], [19.5, 1.0], [19.6, 1.0], [19.7, 1.0], [19.8, 1.0], [19.9, 1.0], [20.0, 1.0], [20.1, 1.0], [20.2, 1.0], [20.3, 1.0], [20.4, 1.0], [20.5, 1.0], [20.6, 1.0], [20.7, 1.0], [20.8, 1.0], [20.9, 1.0], [21.0, 1.0], [21.1, 1.0], [21.2, 1.0], [21.3, 1.0], [21.4, 1.0], [21.5, 1.0], [21.6, 1.0], [21.7, 1.0], [21.8, 1.0], [21.9, 1.0], [22.0, 1.0], [22.1, 1.0], [22.2, 1.0], [22.3, 1.0], [22.4, 1.0], [22.5, 1.0], [22.6, 1.0], [22.7, 1.0], [22.8, 1.0], [22.9, 1.0], [23.0, 1.0], [23.1, 1.0], [23.2, 1.0], [23.3, 1.0], [23.4, 1.0], [23.5, 1.0], [23.6, 1.0], [23.7, 1.0], [23.8, 1.0], [23.9, 1.0], [24.0, 1.0], [24.1, 1.0], [24.2, 1.0], [24.3, 1.0], [24.4, 1.0], [24.5, 1.0], [24.6, 1.0], [24.7, 1.0], [24.8, 1.0], [24.9, 1.0], [25.0, 1.0], [25.1, 1.0], [25.2, 1.0], [25.3, 1.0], [25.4, 1.0], [25.5, 1.0], [25.6, 1.0], [25.7, 1.0], [25.8, 1.0], [25.9, 1.0], [26.0, 1.0], [26.1, 1.0], [26.2, 1.0], [26.3, 1.0], [26.4, 1.0], [26.5, 1.0], [26.6, 1.0], [26.7, 1.0], [26.8, 1.0], [26.9, 1.0], [27.0, 1.0], [27.1, 1.0], [27.2, 1.0], [27.3, 1.0], [27.4, 1.0], [27.5, 1.0], [27.6, 1.0], [27.7, 1.0], [27.8, 1.0], [27.9, 1.0], [28.0, 1.0], [28.1, 1.0], [28.2, 1.0], [28.3, 1.0], [28.4, 1.0], [28.5, 1.0], [28.6, 1.0], [28.7, 1.0], [28.8, 1.0], [28.9, 1.0], [29.0, 1.0], [29.1, 1.0], [29.2, 1.0], [29.3, 1.0], [29.4, 1.0], [29.5, 1.0], [29.6, 1.0], [29.7, 1.0], [29.8, 1.0], [29.9, 1.0], [30.0, 1.0], [30.1, 1.0], [30.2, 1.0], [30.3, 1.0], [30.4, 1.0], [30.5, 1.0], [30.6, 1.0], [30.7, 1.0], [30.8, 1.0], [30.9, 1.0], [31.0, 1.0], [31.1, 1.0], [31.2, 1.0], [31.3, 1.0], [31.4, 1.0], [31.5, 1.0], [31.6, 1.0], [31.7, 1.0], [31.8, 1.0], [31.9, 1.0], [32.0, 1.0], [32.1, 1.0], [32.2, 1.0], [32.3, 1.0], [32.4, 1.0], [32.5, 1.0], [32.6, 1.0], [32.7, 1.0], [32.8, 1.0], [32.9, 1.0], [33.0, 1.0], [33.1, 1.0], [33.2, 1.0], [33.3, 1.0], [33.4, 1.0], [33.5, 1.0], [33.6, 1.0], [33.7, 1.0], [33.8, 1.0], [33.9, 1.0], [34.0, 1.0], [34.1, 1.0], [34.2, 1.0], [34.3, 1.0], [34.4, 1.0], [34.5, 1.0], [34.6, 1.0], [34.7, 1.0], [34.8, 1.0], [34.9, 1.0], [35.0, 1.0], [35.1, 1.0], [35.2, 1.0], [35.3, 1.0], [35.4, 1.0], [35.5, 1.0], [35.6, 1.0], [35.7, 1.0], [35.8, 1.0], [35.9, 1.0], [36.0, 1.0], [36.1, 1.0], [36.2, 1.0], [36.3, 1.0], [36.4, 1.0], [36.5, 1.0], [36.6, 1.0], [36.7, 1.0], [36.8, 1.0], [36.9, 1.0], [37.0, 1.0], [37.1, 1.0], [37.2, 1.0], [37.3, 1.0], [37.4, 1.0], [37.5, 1.0], [37.6, 1.0], [37.7, 1.0], [37.8, 1.0], [37.9, 1.0], [38.0, 1.0], [38.1, 1.0], [38.2, 1.0], [38.3, 1.0], [38.4, 1.0], [38.5, 1.0], [38.6, 1.0], [38.7, 1.0], [38.8, 1.0], [38.9, 1.0], [39.0, 1.0], [39.1, 1.0], [39.2, 1.0], [39.3, 1.0], [39.4, 1.0], [39.5, 1.0], [39.6, 1.0], [39.7, 1.0], [39.8, 1.0], [39.9, 1.0], [40.0, 1.0], [40.1, 1.0], [40.2, 1.0], [40.3, 1.0], [40.4, 1.0], [40.5, 1.0], [40.6, 1.0], [40.7, 1.0], [40.8, 1.0], [40.9, 1.0], [41.0, 1.0], [41.1, 1.0], [41.2, 1.0], [41.3, 1.0], [41.4, 1.0], [41.5, 1.0], [41.6, 1.0], [41.7, 1.0], [41.8, 1.0], [41.9, 1.0], [42.0, 1.0], [42.1, 1.0], [42.2, 1.0], [42.3, 1.0], [42.4, 1.0], [42.5, 1.0], [42.6, 1.0], [42.7, 1.0], [42.8, 1.0], [42.9, 1.0], [43.0, 1.0], [43.1, 1.0], [43.2, 1.0], [43.3, 1.0], [43.4, 1.0], [43.5, 1.0], [43.6, 1.0], [43.7, 1.0], [43.8, 1.0], [43.9, 1.0], [44.0, 1.0], [44.1, 1.0], [44.2, 1.0], [44.3, 1.0], [44.4, 1.0], [44.5, 1.0], [44.6, 1.0], [44.7, 1.0], [44.8, 1.0], [44.9, 1.0], [45.0, 1.0], [45.1, 1.0], [45.2, 1.0], [45.3, 1.0], [45.4, 1.0], [45.5, 1.0], [45.6, 1.0], [45.7, 1.0], [45.8, 1.0], [45.9, 1.0], [46.0, 1.0], [46.1, 2.0], [46.2, 2.0], [46.3, 2.0], [46.4, 2.0], [46.5, 2.0], [46.6, 2.0], [46.7, 2.0], [46.8, 2.0], [46.9, 2.0], [47.0, 2.0], [47.1, 2.0], [47.2, 2.0], [47.3, 2.0], [47.4, 2.0], [47.5, 2.0], [47.6, 2.0], [47.7, 2.0], [47.8, 2.0], [47.9, 2.0], [48.0, 2.0], [48.1, 2.0], [48.2, 2.0], [48.3, 2.0], [48.4, 2.0], [48.5, 2.0], [48.6, 2.0], [48.7, 2.0], [48.8, 2.0], [48.9, 2.0], [49.0, 2.0], [49.1, 2.0], [49.2, 2.0], [49.3, 2.0], [49.4, 2.0], [49.5, 2.0], [49.6, 2.0], [49.7, 2.0], [49.8, 2.0], [49.9, 2.0], [50.0, 2.0], [50.1, 2.0], [50.2, 2.0], [50.3, 2.0], [50.4, 2.0], [50.5, 2.0], [50.6, 2.0], [50.7, 2.0], [50.8, 2.0], [50.9, 2.0], [51.0, 2.0], [51.1, 2.0], [51.2, 2.0], [51.3, 2.0], [51.4, 2.0], [51.5, 2.0], [51.6, 2.0], [51.7, 2.0], [51.8, 2.0], [51.9, 2.0], [52.0, 2.0], [52.1, 2.0], [52.2, 2.0], [52.3, 2.0], [52.4, 2.0], [52.5, 2.0], [52.6, 2.0], [52.7, 2.0], [52.8, 2.0], [52.9, 2.0], [53.0, 2.0], [53.1, 2.0], [53.2, 2.0], [53.3, 2.0], [53.4, 2.0], [53.5, 2.0], [53.6, 2.0], [53.7, 2.0], [53.8, 2.0], [53.9, 2.0], [54.0, 2.0], [54.1, 2.0], [54.2, 2.0], [54.3, 2.0], [54.4, 2.0], [54.5, 2.0], [54.6, 2.0], [54.7, 2.0], [54.8, 2.0], [54.9, 2.0], [55.0, 2.0], [55.1, 2.0], [55.2, 2.0], [55.3, 2.0], [55.4, 2.0], [55.5, 2.0], [55.6, 2.0], [55.7, 2.0], [55.8, 2.0], [55.9, 2.0], [56.0, 2.0], [56.1, 2.0], [56.2, 2.0], [56.3, 2.0], [56.4, 2.0], [56.5, 2.0], [56.6, 2.0], [56.7, 2.0], [56.8, 2.0], [56.9, 2.0], [57.0, 2.0], [57.1, 2.0], [57.2, 2.0], [57.3, 2.0], [57.4, 2.0], [57.5, 2.0], [57.6, 2.0], [57.7, 2.0], [57.8, 2.0], [57.9, 2.0], [58.0, 2.0], [58.1, 2.0], [58.2, 2.0], [58.3, 2.0], [58.4, 2.0], [58.5, 2.0], [58.6, 2.0], [58.7, 2.0], [58.8, 2.0], [58.9, 2.0], [59.0, 2.0], [59.1, 2.0], [59.2, 2.0], [59.3, 2.0], [59.4, 2.0], [59.5, 2.0], [59.6, 2.0], [59.7, 2.0], [59.8, 2.0], [59.9, 2.0], [60.0, 2.0], [60.1, 2.0], [60.2, 2.0], [60.3, 2.0], [60.4, 2.0], [60.5, 2.0], [60.6, 2.0], [60.7, 2.0], [60.8, 2.0], [60.9, 2.0], [61.0, 2.0], [61.1, 2.0], [61.2, 2.0], [61.3, 2.0], [61.4, 2.0], [61.5, 2.0], [61.6, 2.0], [61.7, 2.0], [61.8, 2.0], [61.9, 2.0], [62.0, 2.0], [62.1, 2.0], [62.2, 2.0], [62.3, 2.0], [62.4, 2.0], [62.5, 2.0], [62.6, 2.0], [62.7, 2.0], [62.8, 2.0], [62.9, 2.0], [63.0, 2.0], [63.1, 2.0], [63.2, 2.0], [63.3, 2.0], [63.4, 2.0], [63.5, 2.0], [63.6, 2.0], [63.7, 2.0], [63.8, 2.0], [63.9, 2.0], [64.0, 2.0], [64.1, 2.0], [64.2, 2.0], [64.3, 2.0], [64.4, 2.0], [64.5, 2.0], [64.6, 2.0], [64.7, 2.0], [64.8, 2.0], [64.9, 2.0], [65.0, 2.0], [65.1, 2.0], [65.2, 2.0], [65.3, 2.0], [65.4, 2.0], [65.5, 2.0], [65.6, 2.0], [65.7, 2.0], [65.8, 2.0], [65.9, 2.0], [66.0, 2.0], [66.1, 2.0], [66.2, 2.0], [66.3, 2.0], [66.4, 2.0], [66.5, 2.0], [66.6, 2.0], [66.7, 2.0], [66.8, 2.0], [66.9, 2.0], [67.0, 2.0], [67.1, 2.0], [67.2, 2.0], [67.3, 2.0], [67.4, 2.0], [67.5, 2.0], [67.6, 2.0], [67.7, 2.0], [67.8, 2.0], [67.9, 2.0], [68.0, 2.0], [68.1, 2.0], [68.2, 2.0], [68.3, 2.0], [68.4, 2.0], [68.5, 2.0], [68.6, 2.0], [68.7, 2.0], [68.8, 2.0], [68.9, 2.0], [69.0, 2.0], [69.1, 2.0], [69.2, 2.0], [69.3, 2.0], [69.4, 2.0], [69.5, 2.0], [69.6, 2.0], [69.7, 2.0], [69.8, 2.0], [69.9, 2.0], [70.0, 2.0], [70.1, 2.0], [70.2, 2.0], [70.3, 2.0], [70.4, 2.0], [70.5, 2.0], [70.6, 2.0], [70.7, 2.0], [70.8, 2.0], [70.9, 2.0], [71.0, 2.0], [71.1, 2.0], [71.2, 2.0], [71.3, 2.0], [71.4, 2.0], [71.5, 2.0], [71.6, 2.0], [71.7, 2.0], [71.8, 2.0], [71.9, 2.0], [72.0, 2.0], [72.1, 2.0], [72.2, 2.0], [72.3, 2.0], [72.4, 2.0], [72.5, 2.0], [72.6, 2.0], [72.7, 2.0], [72.8, 2.0], [72.9, 2.0], [73.0, 2.0], [73.1, 2.0], [73.2, 2.0], [73.3, 2.0], [73.4, 2.0], [73.5, 2.0], [73.6, 2.0], [73.7, 2.0], [73.8, 2.0], [73.9, 2.0], [74.0, 2.0], [74.1, 2.0], [74.2, 2.0], [74.3, 2.0], [74.4, 2.0], [74.5, 2.0], [74.6, 2.0], [74.7, 2.0], [74.8, 2.0], [74.9, 2.0], [75.0, 2.0], [75.1, 2.0], [75.2, 2.0], [75.3, 2.0], [75.4, 2.0], [75.5, 2.0], [75.6, 2.0], [75.7, 2.0], [75.8, 2.0], [75.9, 2.0], [76.0, 2.0], [76.1, 2.0], [76.2, 2.0], [76.3, 2.0], [76.4, 2.0], [76.5, 2.0], [76.6, 2.0], [76.7, 2.0], [76.8, 2.0], [76.9, 2.0], [77.0, 2.0], [77.1, 2.0], [77.2, 2.0], [77.3, 2.0], [77.4, 2.0], [77.5, 2.0], [77.6, 2.0], [77.7, 2.0], [77.8, 2.0], [77.9, 2.0], [78.0, 2.0], [78.1, 2.0], [78.2, 2.0], [78.3, 2.0], [78.4, 2.0], [78.5, 2.0], [78.6, 2.0], [78.7, 2.0], [78.8, 2.0], [78.9, 2.0], [79.0, 2.0], [79.1, 2.0], [79.2, 2.0], [79.3, 2.0], [79.4, 2.0], [79.5, 2.0], [79.6, 2.0], [79.7, 2.0], [79.8, 2.0], [79.9, 2.0], [80.0, 2.0], [80.1, 2.0], [80.2, 2.0], [80.3, 2.0], [80.4, 2.0], [80.5, 2.0], [80.6, 2.0], [80.7, 2.0], [80.8, 2.0], [80.9, 2.0], [81.0, 2.0], [81.1, 2.0], [81.2, 2.0], [81.3, 2.0], [81.4, 2.0], [81.5, 2.0], [81.6, 2.0], [81.7, 2.0], [81.8, 2.0], [81.9, 2.0], [82.0, 2.0], [82.1, 2.0], [82.2, 2.0], [82.3, 2.0], [82.4, 2.0], [82.5, 2.0], [82.6, 2.0], [82.7, 2.0], [82.8, 2.0], [82.9, 2.0], [83.0, 2.0], [83.1, 2.0], [83.2, 2.0], [83.3, 2.0], [83.4, 2.0], [83.5, 2.0], [83.6, 2.0], [83.7, 2.0], [83.8, 2.0], [83.9, 2.0], [84.0, 2.0], [84.1, 2.0], [84.2, 2.0], [84.3, 2.0], [84.4, 2.0], [84.5, 2.0], [84.6, 2.0], [84.7, 2.0], [84.8, 2.0], [84.9, 2.0], [85.0, 2.0], [85.1, 2.0], [85.2, 2.0], [85.3, 2.0], [85.4, 2.0], [85.5, 2.0], [85.6, 2.0], [85.7, 2.0], [85.8, 2.0], [85.9, 2.0], [86.0, 2.0], [86.1, 2.0], [86.2, 2.0], [86.3, 2.0], [86.4, 2.0], [86.5, 2.0], [86.6, 2.0], [86.7, 2.0], [86.8, 2.0], [86.9, 2.0], [87.0, 2.0], [87.1, 2.0], [87.2, 2.0], [87.3, 2.0], [87.4, 2.0], [87.5, 2.0], [87.6, 2.0], [87.7, 2.0], [87.8, 2.0], [87.9, 2.0], [88.0, 2.0], [88.1, 2.0], [88.2, 2.0], [88.3, 2.0], [88.4, 2.0], [88.5, 2.0], [88.6, 2.0], [88.7, 2.0], [88.8, 2.0], [88.9, 2.0], [89.0, 2.0], [89.1, 2.0], [89.2, 2.0], [89.3, 2.0], [89.4, 2.0], [89.5, 2.0], [89.6, 2.0], [89.7, 2.0], [89.8, 2.0], [89.9, 2.0], [90.0, 2.0], [90.1, 2.0], [90.2, 3.0], [90.3, 3.0], [90.4, 3.0], [90.5, 3.0], [90.6, 3.0], [90.7, 3.0], [90.8, 3.0], [90.9, 3.0], [91.0, 3.0], [91.1, 3.0], [91.2, 3.0], [91.3, 3.0], [91.4, 3.0], [91.5, 3.0], [91.6, 3.0], [91.7, 3.0], [91.8, 3.0], [91.9, 3.0], [92.0, 3.0], [92.1, 3.0], [92.2, 3.0], [92.3, 3.0], [92.4, 3.0], [92.5, 3.0], [92.6, 3.0], [92.7, 3.0], [92.8, 3.0], [92.9, 3.0], [93.0, 3.0], [93.1, 3.0], [93.2, 3.0], [93.3, 3.0], [93.4, 3.0], [93.5, 3.0], [93.6, 3.0], [93.7, 3.0], [93.8, 3.0], [93.9, 3.0], [94.0, 3.0], [94.1, 3.0], [94.2, 3.0], [94.3, 3.0], [94.4, 3.0], [94.5, 3.0], [94.6, 3.0], [94.7, 3.0], [94.8, 3.0], [94.9, 3.0], [95.0, 3.0], [95.1, 3.0], [95.2, 3.0], [95.3, 3.0], [95.4, 3.0], [95.5, 3.0], [95.6, 3.0], [95.7, 3.0], [95.8, 3.0], [95.9, 3.0], [96.0, 3.0], [96.1, 3.0], [96.2, 3.0], [96.3, 3.0], [96.4, 3.0], [96.5, 3.0], [96.6, 4.0], [96.7, 4.0], [96.8, 4.0], [96.9, 4.0], [97.0, 4.0], [97.1, 4.0], [97.2, 4.0], [97.3, 4.0], [97.4, 4.0], [97.5, 4.0], [97.6, 4.0], [97.7, 4.0], [97.8, 4.0], [97.9, 5.0], [98.0, 5.0], [98.1, 5.0], [98.2, 5.0], [98.3, 6.0], [98.4, 6.0], [98.5, 7.0], [98.6, 7.0], [98.7, 8.0], [98.8, 10.0], [98.9, 12.0], [99.0, 15.0], [99.1, 19.0], [99.2, 26.0], [99.3, 33.0], [99.4, 44.0], [99.5, 53.0], [99.6, 65.0], [99.7, 76.0], [99.8, 91.0], [99.9, 111.0]], "isOverall": false, "label": "POST /review", "isController": false}], "supportsControllersDiscrimination": true, "maxX": 100.0, "title": "Response Time Percentiles"}},
        getOptions: function() {
            return {
                series: {
                    points: { show: false }
                },
                legend: {
                    noColumns: 2,
                    show: true,
                    container: '#legendResponseTimePercentiles'
                },
                xaxis: {
                    tickDecimals: 1,
                    axisLabel: "Percentiles",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Percentile value in ms",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s : %x.2 percentile was %y ms"
                },
                selection: { mode: "xy" },
            };
        },
        createGraph: function() {
            var data = this.data;
            var dataset = prepareData(data.result.series, $("#choicesResponseTimePercentiles"));
            var options = this.getOptions();
            prepareOptions(options, data);
            $.plot($("#flotResponseTimesPercentiles"), dataset, options);
            // setup overview
            $.plot($("#overviewResponseTimesPercentiles"), dataset, prepareOverviewOptions(options));
        }
};

/**
 * @param elementId Id of element where we display message
 */
function setEmptyGraph(elementId) {
    $(function() {
        $(elementId).text("No graph series with filter="+seriesFilter);
    });
}

// Response times percentiles
function refreshResponseTimePercentiles() {
    var infos = responseTimePercentilesInfos;
    prepareSeries(infos.data);
    if(infos.data.result.series.length == 0) {
        setEmptyGraph("#bodyResponseTimePercentiles");
        return;
    }
    if (isGraph($("#flotResponseTimesPercentiles"))){
        infos.createGraph();
    } else {
        var choiceContainer = $("#choicesResponseTimePercentiles");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotResponseTimesPercentiles", "#overviewResponseTimesPercentiles");
        $('#bodyResponseTimePercentiles .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
}

var responseTimeDistributionInfos = {
        data: {"result": {"minY": 3.0, "minX": 0.0, "maxY": 242629.0, "series": [{"data": [[0.0, 242629.0], [300.0, 18.0], [100.0, 310.0], [200.0, 40.0], [400.0, 3.0]], "isOverall": false, "label": "POST /review", "isController": false}], "supportsControllersDiscrimination": true, "granularity": 100, "maxX": 400.0, "title": "Response Time Distribution"}},
        getOptions: function() {
            var granularity = this.data.result.granularity;
            return {
                legend: {
                    noColumns: 2,
                    show: true,
                    container: '#legendResponseTimeDistribution'
                },
                xaxis:{
                    axisLabel: "Response times in ms",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Number of responses",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                bars : {
                    show: true,
                    barWidth: this.data.result.granularity
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: function(label, xval, yval, flotItem){
                        return yval + " responses for " + label + " were between " + xval + " and " + (xval + granularity) + " ms";
                    }
                }
            };
        },
        createGraph: function() {
            var data = this.data;
            var options = this.getOptions();
            prepareOptions(options, data);
            $.plot($("#flotResponseTimeDistribution"), prepareData(data.result.series, $("#choicesResponseTimeDistribution")), options);
        }

};

// Response time distribution
function refreshResponseTimeDistribution() {
    var infos = responseTimeDistributionInfos;
    prepareSeries(infos.data);
    if(infos.data.result.series.length == 0) {
        setEmptyGraph("#bodyResponseTimeDistribution");
        return;
    }
    if (isGraph($("#flotResponseTimeDistribution"))){
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesResponseTimeDistribution");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        $('#footerResponseTimeDistribution .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};


var syntheticResponseTimeDistributionInfos = {
        data: {"result": {"minY": 243000.0, "minX": 0.0, "ticks": [[0, "Requests having \nresponse time <= 500ms"], [1, "Requests having \nresponse time > 500ms and <= 1,500ms"], [2, "Requests having \nresponse time > 1,500ms"], [3, "Requests in error"]], "maxY": 243000.0, "series": [{"data": [[0.0, 243000.0]], "color": "#9ACD32", "isOverall": false, "label": "Requests having \nresponse time <= 500ms", "isController": false}, {"data": [], "color": "yellow", "isOverall": false, "label": "Requests having \nresponse time > 500ms and <= 1,500ms", "isController": false}, {"data": [], "color": "orange", "isOverall": false, "label": "Requests having \nresponse time > 1,500ms", "isController": false}, {"data": [], "color": "#FF6347", "isOverall": false, "label": "Requests in error", "isController": false}], "supportsControllersDiscrimination": false, "maxX": 4.9E-324, "title": "Synthetic Response Times Distribution"}},
        getOptions: function() {
            return {
                legend: {
                    noColumns: 2,
                    show: true,
                    container: '#legendSyntheticResponseTimeDistribution'
                },
                xaxis:{
                    axisLabel: "Response times ranges",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                    tickLength:0,
                    min:-0.5,
                    max:3.5
                },
                yaxis: {
                    axisLabel: "Number of responses",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                bars : {
                    show: true,
                    align: "center",
                    barWidth: 0.25,
                    fill:.75
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: function(label, xval, yval, flotItem){
                        return yval + " " + label;
                    }
                }
            };
        },
        createGraph: function() {
            var data = this.data;
            var options = this.getOptions();
            prepareOptions(options, data);
            options.xaxis.ticks = data.result.ticks;
            $.plot($("#flotSyntheticResponseTimeDistribution"), prepareData(data.result.series, $("#choicesSyntheticResponseTimeDistribution")), options);
        }

};

// Response time distribution
function refreshSyntheticResponseTimeDistribution() {
    var infos = syntheticResponseTimeDistributionInfos;
    prepareSeries(infos.data, true);
    if (isGraph($("#flotSyntheticResponseTimeDistribution"))){
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesSyntheticResponseTimeDistribution");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        $('#footerSyntheticResponseTimeDistribution .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};

var activeThreadsOverTimeInfos = {
        data: {"result": {"minY": 1.1741397288842559, "minX": 1.79675376E12, "maxY": 4.653112795773009, "series": [{"data": [[1.79675382E12, 1.977011494252877], [1.79675399E12, 1.8078197481776017], [1.79675408E12, 2.16688776863889], [1.79675425E12, 2.0588985753774116], [1.7967539E12, 2.0093688362919098], [1.79675407E12, 4.653112795773009], [1.79675416E12, 2.215224641946246], [1.79675433E12, 2.151146467009823], [1.79675383E12, 1.9214780600461887], [1.79675392E12, 2.4772808586762096], [1.79675409E12, 2.0065374737333714], [1.79675426E12, 2.4987473903966597], [1.79675391E12, 2.00072020165646], [1.796754E12, 2.3211038961038875], [1.79675417E12, 2.2125791300796385], [1.79675434E12, 2.1155518394648847], [1.79675397E12, 1.9969230769230786], [1.79675414E12, 2.3670103092783545], [1.7967538E12, 2.2451282051282044], [1.79675431E12, 2.1279364542842725], [1.79675388E12, 1.6162341247929322], [1.79675405E12, 1.9261306532663311], [1.79675422E12, 2.526413155190131], [1.79675439E12, 1.6982758620689655], [1.79675381E12, 2.036410256410253], [1.79675398E12, 2.26331360946746], [1.79675415E12, 2.182407782732074], [1.79675424E12, 2.1175369253172485], [1.79675389E12, 2.324781939456128], [1.79675406E12, 2.1525074421799846], [1.79675423E12, 2.8644128113878997], [1.79675432E12, 2.1288141184232168], [1.79675412E12, 2.4090534979423768], [1.79675429E12, 2.3338707077220717], [1.79675378E12, 1.1741397288842559], [1.79675395E12, 1.8672240802675615], [1.7967542E12, 2.1335434311601333], [1.79675437E12, 2.685582033259035], [1.79675386E12, 2.0269938650306747], [1.79675403E12, 2.00794117647059], [1.79675396E12, 2.616566265060241], [1.79675413E12, 2.327636718750006], [1.7967543E12, 2.3545343351389185], [1.79675379E12, 1.723880597014926], [1.79675404E12, 2.3247086247086233], [1.79675421E12, 2.6651707317073217], [1.79675438E12, 2.1624713958810085], [1.79675387E12, 2.1471153846153888], [1.79675393E12, 2.3327526132404164], [1.7967541E12, 2.275594622543955], [1.79675376E12, 1.5078431372549037], [1.79675427E12, 2.119119474525114], [1.79675401E12, 2.344483985765116], [1.79675418E12, 2.155993431855503], [1.79675384E12, 2.0130630630630626], [1.79675435E12, 2.276258752917637], [1.79675428E12, 2.277990430622018], [1.79675377E12, 1.4692230070635721], [1.79675394E12, 2.1757575757575727], [1.79675411E12, 2.2650037046184224], [1.79675436E12, 2.2822539949537433], [1.79675385E12, 2.090256410256411], [1.79675402E12, 2.1317152103559818], [1.79675419E12, 2.283818075346482]], "isOverall": false, "label": "Clients", "isController": false}], "supportsControllersDiscrimination": false, "granularity": 10000, "maxX": 1.79675439E12, "title": "Active Threads Over Time"}},
        getOptions: function() {
            return {
                series: {
                    stack: true,
                    lines: {
                        show: true,
                        fill: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    mode: "time",
                    timeformat: getTimeFormat(this.data.result.granularity),
                    axisLabel: getElapsedTimeLabel(this.data.result.granularity),
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Number of active threads",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20
                },
                legend: {
                    noColumns: 6,
                    show: true,
                    container: '#legendActiveThreadsOverTime'
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                selection: {
                    mode: 'xy'
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s : At %x there were %y active threads"
                }
            };
        },
        createGraph: function() {
            var data = this.data;
            var dataset = prepareData(data.result.series, $("#choicesActiveThreadsOverTime"));
            var options = this.getOptions();
            prepareOptions(options, data);
            $.plot($("#flotActiveThreadsOverTime"), dataset, options);
            // setup overview
            $.plot($("#overviewActiveThreadsOverTime"), dataset, prepareOverviewOptions(options));
        }
};

// Active Threads Over Time
function refreshActiveThreadsOverTime(fixTimestamps) {
    var infos = activeThreadsOverTimeInfos;
    prepareSeries(infos.data);
    if(fixTimestamps) {
        fixTimeStamps(infos.data.result.series, 0);
    }
    if(isGraph($("#flotActiveThreadsOverTime"))) {
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesActiveThreadsOverTime");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotActiveThreadsOverTime", "#overviewActiveThreadsOverTime");
        $('#footerActiveThreadsOverTime .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};

var timeVsThreadsInfos = {
        data: {"result": {"minY": 1.488254510730249, "minX": 1.0, "maxY": 90.6222222222222, "series": [{"data": [[2.0, 1.8161184079996868], [32.0, 13.72972972972973], [33.0, 51.53846153846155], [3.0, 2.346153846153845], [4.0, 3.2864146561734247], [5.0, 4.89861531115708], [6.0, 6.197138769670946], [7.0, 8.555727554179551], [8.0, 8.671887235708702], [9.0, 10.423991726990696], [10.0, 9.948621553884701], [11.0, 9.740186915887856], [12.0, 12.712746858168762], [13.0, 15.871313672922248], [14.0, 18.224999999999998], [15.0, 11.24022346368715], [1.0, 1.488254510730249], [16.0, 19.232394366197173], [17.0, 6.82608695652174], [18.0, 6.02127659574468], [19.0, 4.6923076923076925], [20.0, 12.0], [21.0, 23.0], [22.0, 16.571428571428573], [23.0, 14.25], [24.0, 23.6], [28.0, 23.500000000000004], [29.0, 21.0], [30.0, 90.6222222222222], [31.0, 18.51428571428572]], "isOverall": false, "label": "POST /review", "isController": false}, {"data": [[2.2629259259258925, 2.304600823045262]], "isOverall": false, "label": "POST /review-Aggregated", "isController": false}], "supportsControllersDiscrimination": true, "maxX": 33.0, "title": "Time VS Threads"}},
        getOptions: function() {
            return {
                series: {
                    lines: {
                        show: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    axisLabel: "Number of active threads",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Average response times in ms",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20
                },
                legend: { noColumns: 2,show: true, container: '#legendTimeVsThreads' },
                selection: {
                    mode: 'xy'
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s: At %x.2 active threads, Average response time was %y.2 ms"
                }
            };
        },
        createGraph: function() {
            var data = this.data;
            var dataset = prepareData(data.result.series, $("#choicesTimeVsThreads"));
            var options = this.getOptions();
            prepareOptions(options, data);
            $.plot($("#flotTimesVsThreads"), dataset, options);
            // setup overview
            $.plot($("#overviewTimesVsThreads"), dataset, prepareOverviewOptions(options));
        }
};

// Time vs threads
function refreshTimeVsThreads(){
    var infos = timeVsThreadsInfos;
    prepareSeries(infos.data);
    if(infos.data.result.series.length == 0) {
        setEmptyGraph("#bodyTimeVsThreads");
        return;
    }
    if(isGraph($("#flotTimesVsThreads"))){
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesTimeVsThreads");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotTimesVsThreads", "#overviewTimesVsThreads");
        $('#footerTimeVsThreads .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};

var bytesThroughputOverTimeInfos = {
        data : {"result": {"minY": 3034.9, "minX": 1.79675376E12, "maxY": 194894.4, "series": [{"data": [[1.79675382E12, 66120.0], [1.79675399E12, 91747.2], [1.79675408E12, 114577.6], [1.79675425E12, 142971.2], [1.7967539E12, 61651.2], [1.79675407E12, 132331.2], [1.79675416E12, 154948.8], [1.79675433E12, 194894.4], [1.79675383E12, 65816.0], [1.79675392E12, 84968.0], [1.79675409E12, 130203.2], [1.79675426E12, 145616.0], [1.79675391E12, 84420.8], [1.796754E12, 93632.0], [1.79675417E12, 148868.8], [1.79675434E12, 181792.0], [1.79675397E12, 98800.0], [1.79675414E12, 117952.0], [1.7967538E12, 59280.0], [1.79675431E12, 179876.8], [1.79675388E12, 55054.4], [1.79675405E12, 120992.0], [1.79675422E12, 147896.0], [1.79675439E12, 3526.4], [1.79675381E12, 59280.0], [1.79675398E12, 92476.8], [1.79675415E12, 149993.6], [1.79675424E12, 146132.8], [1.79675389E12, 59249.6], [1.79675406E12, 132756.8], [1.79675423E12, 170848.0], [1.79675432E12, 184315.2], [1.79675412E12, 110808.0], [1.79675429E12, 188571.2], [1.79675378E12, 29153.6], [1.79675395E12, 90896.0], [1.7967542E12, 154340.8], [1.79675437E12, 177323.2], [1.79675386E12, 49552.0], [1.79675403E12, 103360.0], [1.79675396E12, 100928.0], [1.79675413E12, 124518.4], [1.7967543E12, 173979.2], [1.79675379E12, 61104.0], [1.79675404E12, 130416.0], [1.79675421E12, 155800.0], [1.79675438E12, 185987.2], [1.79675387E12, 63232.0], [1.79675393E12, 87248.0], [1.7967541E12, 117587.2], [1.79675376E12, 31008.0], [1.79675427E12, 171243.2], [1.79675401E12, 85424.0], [1.79675418E12, 148108.8], [1.79675384E12, 67488.0], [1.79675435E12, 182339.2], [1.79675428E12, 190608.0], [1.79675377E12, 30126.4], [1.79675394E12, 90288.0], [1.79675411E12, 123089.6], [1.79675436E12, 180728.0], [1.79675385E12, 59280.0], [1.79675402E12, 93936.0], [1.79675419E12, 155739.2]], "isOverall": false, "label": "Bytes received per second", "isController": false}, {"data": [[1.79675382E12, 56886.2], [1.79675399E12, 78933.2], [1.79675408E12, 98581.7], [1.79675425E12, 122998.0], [1.7967539E12, 53050.8], [1.79675407E12, 113848.6], [1.79675416E12, 133306.0], [1.79675433E12, 167684.8], [1.79675383E12, 56625.1], [1.79675392E12, 73101.8], [1.79675409E12, 112017.7], [1.79675426E12, 125287.2], [1.79675391E12, 72631.5], [1.796754E12, 80557.6], [1.79675417E12, 128078.0], [1.79675434E12, 156398.6], [1.79675397E12, 85004.9], [1.79675414E12, 101484.1], [1.7967538E12, 51001.1], [1.79675431E12, 154759.2], [1.79675388E12, 47368.4], [1.79675405E12, 104097.8], [1.79675422E12, 127241.2], [1.79675439E12, 3034.9], [1.79675381E12, 51007.3], [1.79675398E12, 79561.5], [1.79675415E12, 129048.3], [1.79675424E12, 125728.5], [1.79675389E12, 50975.0], [1.79675406E12, 114210.8], [1.79675423E12, 146990.3], [1.79675432E12, 158576.5], [1.79675412E12, 95328.1], [1.79675429E12, 162231.8], [1.79675378E12, 25086.3], [1.79675395E12, 78200.8], [1.7967542E12, 132785.0], [1.79675437E12, 152555.0], [1.79675386E12, 42634.3], [1.79675403E12, 88931.1], [1.79675396E12, 86827.7], [1.79675413E12, 107124.9], [1.7967543E12, 149683.6], [1.79675379E12, 52565.6], [1.79675404E12, 112203.2], [1.79675421E12, 134043.5], [1.79675438E12, 160011.6], [1.79675387E12, 54402.6], [1.79675393E12, 75061.8], [1.7967541E12, 101168.8], [1.79675376E12, 26678.8], [1.79675427E12, 147327.0], [1.79675401E12, 73497.9], [1.79675418E12, 127420.5], [1.79675384E12, 58067.1], [1.79675435E12, 156869.1], [1.79675428E12, 163984.0], [1.79675377E12, 25924.7], [1.79675394E12, 77673.8], [1.79675411E12, 105891.9], [1.79675436E12, 155495.8], [1.79675385E12, 50997.0], [1.79675402E12, 80812.6], [1.79675419E12, 133998.3]], "isOverall": false, "label": "Bytes sent per second", "isController": false}], "supportsControllersDiscrimination": false, "granularity": 10000, "maxX": 1.79675439E12, "title": "Bytes Throughput Over Time"}},
        getOptions : function(){
            return {
                series: {
                    lines: {
                        show: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    mode: "time",
                    timeformat: getTimeFormat(this.data.result.granularity),
                    axisLabel: getElapsedTimeLabel(this.data.result.granularity) ,
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Bytes / sec",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                legend: {
                    noColumns: 2,
                    show: true,
                    container: '#legendBytesThroughputOverTime'
                },
                selection: {
                    mode: "xy"
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s at %x was %y"
                }
            };
        },
        createGraph : function() {
            var data = this.data;
            var dataset = prepareData(data.result.series, $("#choicesBytesThroughputOverTime"));
            var options = this.getOptions();
            prepareOptions(options, data);
            $.plot($("#flotBytesThroughputOverTime"), dataset, options);
            // setup overview
            $.plot($("#overviewBytesThroughputOverTime"), dataset, prepareOverviewOptions(options));
        }
};

// Bytes throughput Over Time
function refreshBytesThroughputOverTime(fixTimestamps) {
    var infos = bytesThroughputOverTimeInfos;
    prepareSeries(infos.data);
    if(fixTimestamps) {
        fixTimeStamps(infos.data.result.series, 0);
    }
    if(isGraph($("#flotBytesThroughputOverTime"))){
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesBytesThroughputOverTime");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotBytesThroughputOverTime", "#overviewBytesThroughputOverTime");
        $('#footerBytesThroughputOverTime .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
}

var responseTimesOverTimeInfos = {
        data: {"result": {"minY": 1.696796338672771, "minX": 1.79675376E12, "maxY": 5.520101079715157, "series": [{"data": [[1.79675382E12, 2.8422988505747107], [1.79675399E12, 2.174950298210733], [1.79675408E12, 2.432475457681075], [1.79675425E12, 1.9868169253667856], [1.7967539E12, 3.1775147928994074], [1.79675407E12, 5.520101079715157], [1.79675416E12, 1.9878359819501636], [1.79675433E12, 1.7331149586647911], [1.79675383E12, 2.9048498845265573], [1.79675392E12, 3.4372093023255754], [1.79675409E12, 1.851272472565959], [1.79675426E12, 2.1313152400835085], [1.79675391E12, 2.5271876125315083], [1.796754E12, 3.054220779220783], [1.79675417E12, 1.9577292219726325], [1.79675434E12, 1.7202341137123742], [1.79675397E12, 2.219384615384614], [1.79675414E12, 2.560309278350514], [1.7967538E12, 3.389743589743592], [1.79675431E12, 1.727902653371642], [1.79675388E12, 2.4975151849806756], [1.79675405E12, 1.9075376884422095], [1.79675422E12, 2.186639260020548], [1.79675439E12, 3.206896551724139], [1.79675381E12, 2.705641025641026], [1.79675398E12, 2.8767258382642966], [1.79675415E12, 1.9363599513579308], [1.79675424E12, 1.8637403786145237], [1.79675389E12, 3.7316572601333946], [1.79675406E12, 2.0769406915502566], [1.79675423E12, 2.4055160142348853], [1.79675432E12, 1.7090549233052983], [1.79675412E12, 2.6705075445816204], [1.79675429E12, 1.782685797194903], [1.79675378E12, 2.7559958289885307], [1.79675395E12, 2.4444816053511746], [1.7967542E12, 1.8912743746306904], [1.79675437E12, 2.045945482599022], [1.79675386E12, 4.114110429447848], [1.79675403E12, 2.075882352941176], [1.79675396E12, 2.7168674698795137], [1.79675413E12, 2.2536621093750058], [1.7967543E12, 2.021666957889223], [1.79675379E12, 2.372636815920401], [1.79675404E12, 2.399300699300701], [1.79675421E12, 2.3198048780487808], [1.79675438E12, 1.696796338672771], [1.79675387E12, 2.984134615384617], [1.79675393E12, 2.9383275261324076], [1.7967541E12, 2.397362978283352], [1.79675376E12, 3.0284313725490186], [1.79675427E12, 1.7779158530090522], [1.79675401E12, 3.587900355871877], [1.79675418E12, 1.9866584564860403], [1.79675384E12, 2.942792792792792], [1.79675435E12, 1.8057685895298399], [1.79675428E12, 1.7800637958532686], [1.79675377E12, 3.2018163471241174], [1.79675394E12, 2.694612794612796], [1.79675411E12, 2.236601630032108], [1.79675436E12, 1.8817493692178306], [1.79675385E12, 3.5871794871794838], [1.79675402E12, 2.888673139158583], [1.79675419E12, 2.1473745852039894]], "isOverall": false, "label": "POST /review", "isController": false}], "supportsControllersDiscrimination": true, "granularity": 10000, "maxX": 1.79675439E12, "title": "Response Time Over Time"}},
        getOptions: function(){
            return {
                series: {
                    lines: {
                        show: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    mode: "time",
                    timeformat: getTimeFormat(this.data.result.granularity),
                    axisLabel: getElapsedTimeLabel(this.data.result.granularity),
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Average response time in ms",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                legend: {
                    noColumns: 2,
                    show: true,
                    container: '#legendResponseTimesOverTime'
                },
                selection: {
                    mode: 'xy'
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s : at %x Average response time was %y ms"
                }
            };
        },
        createGraph: function() {
            var data = this.data;
            var dataset = prepareData(data.result.series, $("#choicesResponseTimesOverTime"));
            var options = this.getOptions();
            prepareOptions(options, data);
            $.plot($("#flotResponseTimesOverTime"), dataset, options);
            // setup overview
            $.plot($("#overviewResponseTimesOverTime"), dataset, prepareOverviewOptions(options));
        }
};

// Response Times Over Time
function refreshResponseTimeOverTime(fixTimestamps) {
    var infos = responseTimesOverTimeInfos;
    prepareSeries(infos.data);
    if(infos.data.result.series.length == 0) {
        setEmptyGraph("#bodyResponseTimeOverTime");
        return;
    }
    if(fixTimestamps) {
        fixTimeStamps(infos.data.result.series, 0);
    }
    if(isGraph($("#flotResponseTimesOverTime"))){
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesResponseTimesOverTime");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotResponseTimesOverTime", "#overviewResponseTimesOverTime");
        $('#footerResponseTimesOverTime .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};

var latenciesOverTimeInfos = {
        data: {"result": {"minY": 1.6948349133703875, "minX": 1.79675376E12, "maxY": 5.5189524465885444, "series": [{"data": [[1.79675382E12, 2.8404597701149386], [1.79675399E12, 2.1729622266401565], [1.79675408E12, 2.43035287874768], [1.79675425E12, 1.9853285137146528], [1.7967539E12, 3.1770216962524622], [1.79675407E12, 5.5189524465885444], [1.79675416E12, 1.9874435942711404], [1.79675433E12, 1.7326470129465024], [1.79675383E12, 2.9034642032332525], [1.79675392E12, 3.435778175313054], [1.79675409E12, 1.8494046229278533], [1.79675426E12, 2.1302713987473876], [1.79675391E12, 2.5250270075621173], [1.796754E12, 3.0532467532467478], [1.79675417E12, 1.9550745354298558], [1.79675434E12, 1.7178929765886262], [1.79675397E12, 2.2169230769230737], [1.79675414E12, 2.5597938144330024], [1.7967538E12, 3.3866666666666685], [1.79675431E12, 1.7258745986141661], [1.79675388E12, 2.49641082274986], [1.79675405E12, 1.907035175879401], [1.79675422E12, 2.1845837615621866], [1.79675439E12, 3.206896551724139], [1.79675381E12, 2.702051282051284], [1.79675398E12, 2.875410913872454], [1.79675415E12, 1.9347385488447495], [1.79675424E12, 1.861452049095073], [1.79675389E12, 3.730631092868133], [1.79675406E12, 2.0751087703228777], [1.79675423E12, 2.4042704626334435], [1.79675432E12, 1.7074055747979562], [1.79675412E12, 2.6683127572016487], [1.79675429E12, 1.7812348863453145], [1.79675378E12, 2.747653806047968], [1.79675395E12, 2.4434782608695658], [1.7967542E12, 1.8893047075044345], [1.79675437E12, 2.0452597291273795], [1.79675386E12, 4.112883435582823], [1.79675403E12, 2.0744117647058866], [1.79675396E12, 2.7156626506024115], [1.79675413E12, 2.2514648437499964], [1.7967543E12, 2.02009435610693], [1.79675379E12, 2.368159203980098], [1.79675404E12, 2.398135198135204], [1.79675421E12, 2.3178536585365808], [1.79675438E12, 1.6948349133703875], [1.79675387E12, 2.984134615384617], [1.79675393E12, 2.936236933797905], [1.7967541E12, 2.395036194415719], [1.79675376E12, 3.0088235294117647], [1.79675427E12, 1.7763181253328575], [1.79675401E12, 3.587188612099636], [1.79675418E12, 1.9854269293924482], [1.79675384E12, 2.9409909909909935], [1.79675435E12, 1.8052684228076024], [1.79675428E12, 1.7778309409888347], [1.79675377E12, 3.1957618567103907], [1.79675394E12, 2.6932659932659924], [1.79675411E12, 2.2351197826623883], [1.79675436E12, 1.8795626576955458], [1.79675385E12, 3.58410256410256], [1.79675402E12, 2.8877022653721607], [1.79675419E12, 2.145813000195198]], "isOverall": false, "label": "POST /review", "isController": false}], "supportsControllersDiscrimination": true, "granularity": 10000, "maxX": 1.79675439E12, "title": "Latencies Over Time"}},
        getOptions: function() {
            return {
                series: {
                    lines: {
                        show: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    mode: "time",
                    timeformat: getTimeFormat(this.data.result.granularity),
                    axisLabel: getElapsedTimeLabel(this.data.result.granularity),
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Average response latencies in ms",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                legend: {
                    noColumns: 2,
                    show: true,
                    container: '#legendLatenciesOverTime'
                },
                selection: {
                    mode: 'xy'
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s : at %x Average latency was %y ms"
                }
            };
        },
        createGraph: function () {
            var data = this.data;
            var dataset = prepareData(data.result.series, $("#choicesLatenciesOverTime"));
            var options = this.getOptions();
            prepareOptions(options, data);
            $.plot($("#flotLatenciesOverTime"), dataset, options);
            // setup overview
            $.plot($("#overviewLatenciesOverTime"), dataset, prepareOverviewOptions(options));
        }
};

// Latencies Over Time
function refreshLatenciesOverTime(fixTimestamps) {
    var infos = latenciesOverTimeInfos;
    prepareSeries(infos.data);
    if(infos.data.result.series.length == 0) {
        setEmptyGraph("#bodyLatenciesOverTime");
        return;
    }
    if(fixTimestamps) {
        fixTimeStamps(infos.data.result.series, 0);
    }
    if(isGraph($("#flotLatenciesOverTime"))) {
        infos.createGraph();
    }else {
        var choiceContainer = $("#choicesLatenciesOverTime");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotLatenciesOverTime", "#overviewLatenciesOverTime");
        $('#footerLatenciesOverTime .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};

var connectTimeOverTimeInfos = {
        data: {"result": {"minY": 0.012695312499999998, "minX": 1.79675376E12, "maxY": 0.0774509803921567, "series": [{"data": [[1.79675382E12, 0.02942528735632183], [1.79675399E12, 0.02087475149105367], [1.79675408E12, 0.018572565667285792], [1.79675425E12, 0.01445885604933021], [1.7967539E12, 0.028106508875739646], [1.79675407E12, 0.019297036526533425], [1.79675416E12, 0.018442220914263213], [1.79675433E12, 0.020277647792856082], [1.79675383E12, 0.02401847575057741], [1.79675392E12, 0.02182468694096602], [1.79675409E12, 0.017744571561989286], [1.79675426E12, 0.016283924843423808], [1.79675391E12, 0.02340655383507385], [1.796754E12, 0.016883116883116903], [1.79675417E12, 0.01919542577088012], [1.79675434E12, 0.01872909698996649], [1.79675397E12, 0.02030769230769233], [1.79675414E12, 0.0188144329896907], [1.7967538E12, 0.029230769230769196], [1.79675431E12, 0.01757647456481326], [1.79675388E12, 0.024848150193263363], [1.79675405E12, 0.019849246231155776], [1.79675422E12, 0.021171634121274402], [1.79675439E12, 0.03448275862068964], [1.79675381E12, 0.02666666666666665], [1.79675398E12, 0.021696252465483266], [1.79675415E12, 0.0180381029590596], [1.79675424E12, 0.017266486374037854], [1.79675389E12, 0.028219599794766535], [1.79675406E12, 0.01877719258071905], [1.79675423E12, 0.0188612099644128], [1.79675432E12, 0.019132442685139455], [1.79675412E12, 0.020576131687242816], [1.79675429E12, 0.018055779461550892], [1.79675378E12, 0.04588112617309695], [1.79675395E12, 0.021739130434782577], [1.7967542E12, 0.017923970848926503], [1.79675437E12, 0.01525801474369965], [1.79675386E12, 0.030061349693251582], [1.79675403E12, 0.01941176470588236], [1.79675396E12, 0.02289156626506033], [1.79675413E12, 0.012695312499999998], [1.7967543E12, 0.01712388607373759], [1.79675379E12, 0.03681592039800999], [1.79675404E12, 0.015850815850815873], [1.79675421E12, 0.019902439024390275], [1.79675438E12, 0.014710689767898006], [1.79675387E12, 0.020192307692307697], [1.79675393E12, 0.020557491289198634], [1.7967541E12, 0.017063081695966945], [1.79675376E12, 0.0774509803921567], [1.79675427E12, 0.01846263092490684], [1.79675401E12, 0.019217081850533838], [1.79675418E12, 0.017857142857142936], [1.79675384E12, 0.020720720720720766], [1.79675435E12, 0.0163387795931977], [1.79675428E12, 0.02009569377990435], [1.79675377E12, 0.05146316851664981], [1.79675394E12, 0.017845117845117883], [1.79675411E12, 0.020498888614472674], [1.79675436E12, 0.01715727502102614], [1.79675385E12, 0.02820512820512815], [1.79675402E12, 0.021035598705501663], [1.79675419E12, 0.014639859457349217]], "isOverall": false, "label": "POST /review", "isController": false}], "supportsControllersDiscrimination": true, "granularity": 10000, "maxX": 1.79675439E12, "title": "Connect Time Over Time"}},
        getOptions: function() {
            return {
                series: {
                    lines: {
                        show: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    mode: "time",
                    timeformat: getTimeFormat(this.data.result.granularity),
                    axisLabel: getConnectTimeLabel(this.data.result.granularity),
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Average Connect Time in ms",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                legend: {
                    noColumns: 2,
                    show: true,
                    container: '#legendConnectTimeOverTime'
                },
                selection: {
                    mode: 'xy'
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s : at %x Average connect time was %y ms"
                }
            };
        },
        createGraph: function () {
            var data = this.data;
            var dataset = prepareData(data.result.series, $("#choicesConnectTimeOverTime"));
            var options = this.getOptions();
            prepareOptions(options, data);
            $.plot($("#flotConnectTimeOverTime"), dataset, options);
            // setup overview
            $.plot($("#overviewConnectTimeOverTime"), dataset, prepareOverviewOptions(options));
        }
};

// Connect Time Over Time
function refreshConnectTimeOverTime(fixTimestamps) {
    var infos = connectTimeOverTimeInfos;
    prepareSeries(infos.data);
    if(infos.data.result.series.length == 0) {
        setEmptyGraph("#bodyConnectTimeOverTime");
        return;
    }
    if(fixTimestamps) {
        fixTimeStamps(infos.data.result.series, 0);
    }
    if(isGraph($("#flotConnectTimeOverTime"))) {
        infos.createGraph();
    }else {
        var choiceContainer = $("#choicesConnectTimeOverTime");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotConnectTimeOverTime", "#overviewConnectTimeOverTime");
        $('#footerConnectTimeOverTime .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};

var responseTimePercentilesOverTimeInfos = {
        data: {"result": {"minY": 0.0, "minX": 1.79675376E12, "maxY": 432.0, "series": [{"data": [[1.79675382E12, 224.0], [1.79675399E12, 118.0], [1.79675408E12, 105.0], [1.79675425E12, 154.0], [1.7967539E12, 214.0], [1.79675407E12, 432.0], [1.79675416E12, 130.0], [1.79675433E12, 16.0], [1.79675383E12, 289.0], [1.79675392E12, 377.0], [1.79675409E12, 155.0], [1.79675426E12, 113.0], [1.79675391E12, 127.0], [1.796754E12, 251.0], [1.79675417E12, 108.0], [1.79675434E12, 25.0], [1.79675397E12, 161.0], [1.79675414E12, 159.0], [1.7967538E12, 318.0], [1.79675431E12, 16.0], [1.79675388E12, 250.0], [1.79675405E12, 82.0], [1.79675422E12, 100.0], [1.79675439E12, 98.0], [1.79675381E12, 134.0], [1.79675398E12, 143.0], [1.79675415E12, 106.0], [1.79675424E12, 101.0], [1.79675389E12, 209.0], [1.79675406E12, 109.0], [1.79675423E12, 246.0], [1.79675432E12, 62.0], [1.79675412E12, 119.0], [1.79675429E12, 101.0], [1.79675378E12, 145.0], [1.79675395E12, 103.0], [1.7967542E12, 95.0], [1.79675437E12, 107.0], [1.79675386E12, 323.0], [1.79675403E12, 113.0], [1.79675396E12, 116.0], [1.79675413E12, 112.0], [1.7967543E12, 16.0], [1.79675379E12, 139.0], [1.79675404E12, 107.0], [1.79675421E12, 155.0], [1.79675438E12, 19.0], [1.79675387E12, 210.0], [1.79675393E12, 179.0], [1.7967541E12, 193.0], [1.79675376E12, 128.0], [1.79675427E12, 100.0], [1.79675401E12, 248.0], [1.79675418E12, 109.0], [1.79675384E12, 188.0], [1.79675435E12, 111.0], [1.79675428E12, 71.0], [1.79675377E12, 123.0], [1.79675394E12, 227.0], [1.79675411E12, 135.0], [1.79675436E12, 135.0], [1.79675385E12, 285.0], [1.79675402E12, 259.0], [1.79675419E12, 119.0]], "isOverall": false, "label": "Max", "isController": false}, {"data": [[1.79675382E12, 0.0], [1.79675399E12, 0.0], [1.79675408E12, 0.0], [1.79675425E12, 0.0], [1.7967539E12, 0.0], [1.79675407E12, 0.0], [1.79675416E12, 0.0], [1.79675433E12, 0.0], [1.79675383E12, 0.0], [1.79675392E12, 0.0], [1.79675409E12, 0.0], [1.79675426E12, 0.0], [1.79675391E12, 0.0], [1.796754E12, 0.0], [1.79675417E12, 0.0], [1.79675434E12, 0.0], [1.79675397E12, 0.0], [1.79675414E12, 0.0], [1.7967538E12, 0.0], [1.79675431E12, 0.0], [1.79675388E12, 0.0], [1.79675405E12, 0.0], [1.79675422E12, 0.0], [1.79675439E12, 1.0], [1.79675381E12, 0.0], [1.79675398E12, 0.0], [1.79675415E12, 0.0], [1.79675424E12, 0.0], [1.79675389E12, 0.0], [1.79675406E12, 0.0], [1.79675423E12, 0.0], [1.79675432E12, 0.0], [1.79675412E12, 0.0], [1.79675429E12, 0.0], [1.79675378E12, 0.0], [1.79675395E12, 0.0], [1.7967542E12, 0.0], [1.79675437E12, 0.0], [1.79675386E12, 0.0], [1.79675403E12, 0.0], [1.79675396E12, 0.0], [1.79675413E12, 0.0], [1.7967543E12, 0.0], [1.79675379E12, 0.0], [1.79675404E12, 0.0], [1.79675421E12, 0.0], [1.79675438E12, 0.0], [1.79675387E12, 0.0], [1.79675393E12, 0.0], [1.7967541E12, 0.0], [1.79675376E12, 1.0], [1.79675427E12, 0.0], [1.79675401E12, 0.0], [1.79675418E12, 0.0], [1.79675384E12, 0.0], [1.79675435E12, 0.0], [1.79675428E12, 0.0], [1.79675377E12, 0.0], [1.79675394E12, 0.0], [1.79675411E12, 0.0], [1.79675436E12, 0.0], [1.79675385E12, 0.0], [1.79675402E12, 0.0], [1.79675419E12, 0.0]], "isOverall": false, "label": "Min", "isController": false}, {"data": [[1.79675382E12, 3.0], [1.79675399E12, 2.0], [1.79675408E12, 3.0], [1.79675425E12, 2.0], [1.7967539E12, 3.0], [1.79675407E12, 6.0], [1.79675416E12, 2.0], [1.79675433E12, 2.0], [1.79675383E12, 2.0], [1.79675392E12, 3.0], [1.79675409E12, 2.0], [1.79675426E12, 2.0], [1.79675391E12, 3.0], [1.796754E12, 2.0], [1.79675417E12, 2.0], [1.79675434E12, 2.0], [1.79675397E12, 2.0], [1.79675414E12, 2.0], [1.7967538E12, 3.0], [1.79675431E12, 2.0], [1.79675388E12, 2.0], [1.79675405E12, 2.0], [1.79675422E12, 2.0], [1.79675439E12, 2.0], [1.79675381E12, 3.0], [1.79675398E12, 2.0], [1.79675415E12, 2.0], [1.79675424E12, 2.0], [1.79675389E12, 3.0], [1.79675406E12, 3.0], [1.79675423E12, 2.0], [1.79675432E12, 2.0], [1.79675412E12, 3.0], [1.79675429E12, 2.0], [1.79675378E12, 3.0], [1.79675395E12, 3.0], [1.7967542E12, 2.0], [1.79675437E12, 3.0], [1.79675386E12, 3.0], [1.79675403E12, 2.0], [1.79675396E12, 3.0], [1.79675413E12, 2.0], [1.7967543E12, 3.0], [1.79675379E12, 3.0], [1.79675404E12, 3.0], [1.79675421E12, 3.0], [1.79675438E12, 2.0], [1.79675387E12, 2.0], [1.79675393E12, 3.0], [1.7967541E12, 2.0], [1.79675376E12, 3.0], [1.79675427E12, 2.0], [1.79675401E12, 3.0], [1.79675418E12, 2.0], [1.79675384E12, 3.0], [1.79675435E12, 2.0], [1.79675428E12, 2.0], [1.79675377E12, 3.0], [1.79675394E12, 3.0], [1.79675411E12, 3.0], [1.79675436E12, 2.0], [1.79675385E12, 3.0], [1.79675402E12, 3.0], [1.79675419E12, 2.0]], "isOverall": false, "label": "90th percentile", "isController": false}, {"data": [[1.79675382E12, 63.719999999999345], [1.79675399E12, 31.0], [1.79675408E12, 13.300000000000182], [1.79675425E12, 10.0], [1.7967539E12, 82.71000000000004], [1.79675407E12, 86.68000000000029], [1.79675416E12, 9.0], [1.79675433E12, 4.0], [1.79675383E12, 52.04000000000087], [1.79675392E12, 54.039999999999964], [1.79675409E12, 7.0], [1.79675426E12, 16.0], [1.79675391E12, 47.0], [1.796754E12, 80.19000000000005], [1.79675417E12, 6.0], [1.79675434E12, 4.0], [1.79675397E12, 22.93999999999869], [1.79675414E12, 60.190000000000055], [1.7967538E12, 85.98000000000002], [1.79675431E12, 4.0], [1.79675388E12, 44.39999999999941], [1.79675405E12, 5.0], [1.79675422E12, 17.340000000000146], [1.79675439E12, 96.80999999999999], [1.79675381E12, 58.960000000000036], [1.79675398E12, 68.57000000000016], [1.79675415E12, 6.0], [1.79675424E12, 4.0], [1.79675389E12, 87.5], [1.79675406E12, 5.319999999999709], [1.79675423E12, 14.0], [1.79675432E12, 3.0], [1.79675412E12, 45.07999999999993], [1.79675429E12, 3.0], [1.79675378E12, 60.59999999999991], [1.79675395E12, 16.540000000000873], [1.7967542E12, 5.0], [1.79675437E12, 11.0], [1.79675386E12, 92.52000000000044], [1.79675403E12, 22.0], [1.79675396E12, 44.0], [1.79675413E12, 35.05999999999949], [1.7967543E12, 6.0], [1.79675379E12, 37.0], [1.79675404E12, 13.0], [1.79675421E12, 16.0], [1.79675438E12, 3.0], [1.79675387E12, 80.19000000000005], [1.79675393E12, 58.86999999999989], [1.7967541E12, 32.0], [1.79675376E12, 54.57999999999993], [1.79675427E12, 4.0], [1.79675401E12, 90.67999999999847], [1.79675418E12, 11.0], [1.79675384E12, 56.94999999999982], [1.79675435E12, 4.0], [1.79675428E12, 4.289999999999964], [1.79675377E12, 72.16000000000008], [1.79675394E12, 53.57999999999993], [1.79675411E12, 14.5], [1.79675436E12, 5.0], [1.79675385E12, 77.0], [1.79675402E12, 51.090000000000146], [1.79675419E12, 14.0]], "isOverall": false, "label": "99th percentile", "isController": false}, {"data": [[1.79675382E12, 1.0], [1.79675399E12, 1.0], [1.79675408E12, 2.0], [1.79675425E12, 2.0], [1.7967539E12, 2.0], [1.79675407E12, 2.0], [1.79675416E12, 2.0], [1.79675433E12, 2.0], [1.79675383E12, 1.0], [1.79675392E12, 1.0], [1.79675409E12, 1.0], [1.79675426E12, 2.0], [1.79675391E12, 2.0], [1.796754E12, 1.0], [1.79675417E12, 2.0], [1.79675434E12, 2.0], [1.79675397E12, 1.0], [1.79675414E12, 1.0], [1.7967538E12, 1.0], [1.79675431E12, 2.0], [1.79675388E12, 1.0], [1.79675405E12, 1.0], [1.79675422E12, 2.0], [1.79675439E12, 2.0], [1.79675381E12, 2.0], [1.79675398E12, 1.0], [1.79675415E12, 2.0], [1.79675424E12, 2.0], [1.79675389E12, 2.0], [1.79675406E12, 2.0], [1.79675423E12, 2.0], [1.79675432E12, 2.0], [1.79675412E12, 2.0], [1.79675429E12, 2.0], [1.79675378E12, 2.0], [1.79675395E12, 1.5], [1.7967542E12, 2.0], [1.79675437E12, 2.0], [1.79675386E12, 1.0], [1.79675403E12, 1.0], [1.79675396E12, 2.0], [1.79675413E12, 1.0], [1.7967543E12, 2.0], [1.79675379E12, 1.0], [1.79675404E12, 2.0], [1.79675421E12, 2.0], [1.79675438E12, 2.0], [1.79675387E12, 1.0], [1.79675393E12, 1.0], [1.7967541E12, 2.0], [1.79675376E12, 2.0], [1.79675427E12, 2.0], [1.79675401E12, 1.0], [1.79675418E12, 2.0], [1.79675384E12, 1.0], [1.79675435E12, 2.0], [1.79675428E12, 2.0], [1.79675377E12, 2.0], [1.79675394E12, 1.0], [1.79675411E12, 2.0], [1.79675436E12, 2.0], [1.79675385E12, 2.0], [1.79675402E12, 1.0], [1.79675419E12, 2.0]], "isOverall": false, "label": "Median", "isController": false}, {"data": [[1.79675382E12, 3.0], [1.79675399E12, 3.0], [1.79675408E12, 4.0], [1.79675425E12, 3.0], [1.7967539E12, 4.0], [1.79675407E12, 13.0], [1.79675416E12, 3.0], [1.79675433E12, 3.0], [1.79675383E12, 3.0], [1.79675392E12, 4.0], [1.79675409E12, 2.0], [1.79675426E12, 3.0], [1.79675391E12, 3.0], [1.796754E12, 3.0], [1.79675417E12, 3.0], [1.79675434E12, 3.0], [1.79675397E12, 3.0], [1.79675414E12, 3.0], [1.7967538E12, 3.0], [1.79675431E12, 3.0], [1.79675388E12, 3.0], [1.79675405E12, 3.0], [1.79675422E12, 3.0], [1.79675439E12, 2.0], [1.79675381E12, 3.0], [1.79675398E12, 3.0], [1.79675415E12, 3.0], [1.79675424E12, 3.0], [1.79675389E12, 5.0], [1.79675406E12, 3.0], [1.79675423E12, 3.0], [1.79675432E12, 3.0], [1.79675412E12, 4.0], [1.79675429E12, 3.0], [1.79675378E12, 3.0], [1.79675395E12, 5.0], [1.7967542E12, 3.0], [1.79675437E12, 3.0], [1.79675386E12, 3.0], [1.79675403E12, 3.0], [1.79675396E12, 3.0], [1.79675413E12, 3.0], [1.7967543E12, 4.0], [1.79675379E12, 3.0], [1.79675404E12, 4.0], [1.79675421E12, 3.0], [1.79675438E12, 3.0], [1.79675387E12, 3.0], [1.79675393E12, 4.0], [1.7967541E12, 3.0], [1.79675376E12, 4.0], [1.79675427E12, 3.0], [1.79675401E12, 4.0], [1.79675418E12, 3.0], [1.79675384E12, 3.0], [1.79675435E12, 3.0], [1.79675428E12, 3.0], [1.79675377E12, 4.0], [1.79675394E12, 3.0], [1.79675411E12, 4.0], [1.79675436E12, 3.0], [1.79675385E12, 4.0], [1.79675402E12, 3.0], [1.79675419E12, 3.0]], "isOverall": false, "label": "95th percentile", "isController": false}], "supportsControllersDiscrimination": false, "granularity": 10000, "maxX": 1.79675439E12, "title": "Response Time Percentiles Over Time (successful requests only)"}},
        getOptions: function() {
            return {
                series: {
                    lines: {
                        show: true,
                        fill: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    mode: "time",
                    timeformat: getTimeFormat(this.data.result.granularity),
                    axisLabel: getElapsedTimeLabel(this.data.result.granularity),
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Response Time in ms",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                legend: {
                    noColumns: 2,
                    show: true,
                    container: '#legendResponseTimePercentilesOverTime'
                },
                selection: {
                    mode: 'xy'
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s : at %x Response time was %y ms"
                }
            };
        },
        createGraph: function () {
            var data = this.data;
            var dataset = prepareData(data.result.series, $("#choicesResponseTimePercentilesOverTime"));
            var options = this.getOptions();
            prepareOptions(options, data);
            $.plot($("#flotResponseTimePercentilesOverTime"), dataset, options);
            // setup overview
            $.plot($("#overviewResponseTimePercentilesOverTime"), dataset, prepareOverviewOptions(options));
        }
};

// Response Time Percentiles Over Time
function refreshResponseTimePercentilesOverTime(fixTimestamps) {
    var infos = responseTimePercentilesOverTimeInfos;
    prepareSeries(infos.data);
    if(fixTimestamps) {
        fixTimeStamps(infos.data.result.series, 0);
    }
    if(isGraph($("#flotResponseTimePercentilesOverTime"))) {
        infos.createGraph();
    }else {
        var choiceContainer = $("#choicesResponseTimePercentilesOverTime");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotResponseTimePercentilesOverTime", "#overviewResponseTimePercentilesOverTime");
        $('#footerResponseTimePercentilesOverTime .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};


var responseTimeVsRequestInfos = {
    data: {"result": {"minY": 1.0, "minX": 51.0, "maxY": 4.0, "series": [{"data": [[51.0, 2.0], [60.0, 2.0], [70.0, 2.0], [77.0, 2.0], [81.0, 2.0], [80.0, 2.0], [90.0, 2.0], [89.0, 2.0], [100.0, 2.0], [102.0, 2.0], [105.0, 2.0], [110.0, 1.0], [113.0, 2.0], [116.0, 2.0], [120.0, 2.0], [123.0, 2.0], [126.0, 2.0], [129.0, 1.0], [130.0, 2.0], [131.0, 1.0], [140.0, 1.0], [147.0, 1.0], [150.0, 1.0], [153.0, 2.0], [156.0, 2.0], [158.0, 1.0], [160.0, 1.0], [166.0, 1.0], [165.0, 1.0], [170.0, 2.0], [175.0, 2.0], [169.0, 1.0], [180.0, 1.0], [179.0, 1.0], [183.0, 2.0], [181.0, 1.0], [190.0, 1.0], [184.0, 2.0], [199.0, 1.0], [195.0, 1.0], [198.0, 1.0], [200.0, 1.0], [205.0, 1.0], [206.0, 1.0], [204.0, 1.0], [207.0, 2.0], [202.0, 1.0], [203.0, 1.0], [201.0, 1.0], [211.0, 1.0], [210.0, 1.0], [212.0, 1.0], [209.0, 2.0], [215.0, 1.0], [220.0, 1.0], [223.0, 2.0], [217.0, 2.0], [222.0, 1.0], [216.0, 1.0], [230.0, 1.0], [224.0, 1.0], [226.0, 1.0], [225.0, 2.0], [231.0, 1.0], [227.0, 1.0], [237.0, 1.0], [233.0, 2.0], [234.0, 1.0], [232.0, 1.0], [235.0, 2.0], [236.0, 1.0], [240.0, 1.0], [244.0, 1.0], [241.0, 2.0], [247.0, 1.0], [250.0, 1.0], [249.0, 2.0], [251.0, 1.0], [253.0, 2.0], [261.0, 1.0], [259.0, 2.0], [260.0, 2.0], [270.0, 2.0], [266.0, 2.0], [262.0, 2.0], [269.0, 1.0], [280.0, 2.0], [272.0, 1.0], [281.0, 1.0], [283.0, 2.0], [287.0, 1.0], [273.0, 4.0], [290.0, 1.0], [288.0, 2.0], [300.0, 1.0], [292.0, 2.0], [299.0, 2.0], [297.0, 1.0], [295.0, 1.0], [307.0, 1.0], [318.0, 2.0], [308.0, 1.0], [310.0, 1.0], [306.0, 1.0], [316.0, 1.0], [311.0, 1.0], [305.0, 2.0], [315.0, 2.0], [313.0, 1.0], [335.0, 1.0], [330.0, 1.0], [322.0, 1.0], [320.0, 1.0], [328.0, 2.0], [327.0, 1.0], [324.0, 1.0], [332.0, 1.0], [329.0, 1.0], [323.0, 1.0], [340.0, 2.0], [338.0, 1.0], [336.0, 1.0], [350.0, 2.0], [343.0, 1.0], [345.0, 2.0], [365.0, 1.0], [366.0, 1.0], [357.0, 1.0], [360.0, 1.0], [353.0, 2.0], [355.0, 2.0], [364.0, 1.0], [359.0, 2.0], [352.0, 1.0], [354.0, 1.0], [363.0, 1.0], [361.0, 2.0], [375.0, 2.0], [380.0, 1.0], [370.0, 1.0], [379.0, 1.0], [368.0, 2.0], [382.0, 2.0], [381.0, 1.0], [387.0, 1.0], [395.0, 2.0], [394.0, 1.0], [393.0, 1.0], [388.0, 1.0], [392.0, 2.0], [399.0, 2.0], [385.0, 1.0], [389.0, 2.0], [390.0, 1.0], [391.0, 1.0], [400.0, 1.0], [406.0, 2.0], [403.0, 1.0], [410.0, 2.0], [414.0, 2.0], [409.0, 2.0], [405.0, 2.0], [407.0, 1.0], [408.0, 1.0], [419.0, 2.0], [422.0, 1.0], [420.0, 2.0], [427.0, 1.0], [423.0, 2.0], [431.0, 1.0], [424.0, 1.0], [425.0, 1.0], [426.0, 2.0], [430.0, 2.0], [428.0, 2.0], [429.0, 1.0], [444.0, 1.0], [432.0, 2.0], [440.0, 2.0], [435.0, 2.0], [442.0, 2.0], [446.0, 1.0], [433.0, 2.0], [436.0, 2.0], [439.0, 2.0], [447.0, 1.0], [449.0, 2.0], [460.0, 2.0], [455.0, 1.0], [461.0, 1.0], [453.0, 2.0], [459.0, 2.0], [452.0, 2.0], [450.0, 1.0], [458.0, 1.0], [476.0, 1.0], [475.0, 2.0], [468.0, 1.0], [470.0, 1.0], [478.0, 2.0], [474.0, 1.0], [465.0, 2.0], [467.0, 2.0], [479.0, 2.0], [494.0, 2.0], [482.0, 2.0], [489.0, 2.0], [480.0, 2.0], [490.0, 2.0], [487.0, 2.0], [486.0, 2.0], [493.0, 2.0], [495.0, 1.0], [488.0, 2.0], [499.0, 3.0], [498.0, 2.0], [505.0, 2.0], [503.0, 2.0], [497.0, 1.0], [510.0, 2.0], [509.0, 2.0], [496.0, 2.0], [500.0, 2.0], [507.0, 1.0], [519.0, 2.0], [532.0, 2.0], [535.0, 2.0], [531.0, 2.0], [530.0, 2.0], [514.0, 2.0], [517.0, 2.0], [516.0, 2.0], [515.0, 2.0], [518.0, 1.0], [543.0, 2.0], [520.0, 1.0], [540.0, 2.0], [541.0, 1.0], [536.0, 2.0], [521.0, 2.0], [525.0, 1.0], [523.0, 2.0], [547.0, 1.0], [550.0, 2.0], [568.0, 2.0], [549.0, 2.0], [548.0, 2.0], [552.0, 1.0], [554.0, 2.0], [566.0, 1.0], [564.0, 2.0], [563.0, 2.0], [560.0, 2.0], [574.0, 2.0], [570.0, 2.0], [571.0, 2.0], [572.0, 2.0], [569.0, 2.0], [553.0, 2.0], [556.0, 2.0], [557.0, 2.0], [555.0, 2.0], [544.0, 2.0], [546.0, 2.0], [545.0, 2.0], [559.0, 2.0], [558.0, 2.0], [593.0, 1.0], [600.0, 2.0], [585.0, 2.0], [584.0, 2.0], [587.0, 2.0], [589.0, 2.0], [590.0, 2.0], [596.0, 2.0], [597.0, 2.0], [606.0, 2.0], [604.0, 2.0], [602.0, 2.0], [605.0, 2.0], [591.0, 2.0], [582.0, 2.0], [579.0, 2.0], [594.0, 2.0], [592.0, 2.0], [607.0, 2.0], [633.0, 2.0], [636.0, 2.0], [638.0, 4.0], [610.0, 2.0], [615.0, 2.0], [632.0, 2.0], [613.0, 2.0], [614.0, 2.0], [637.0, 2.0], [620.0, 2.0], [609.0, 2.0], [635.0, 2.0], [634.0, 2.0], [630.0, 2.0], [626.0, 2.0], [627.0, 2.0], [631.0, 2.0], [639.0, 2.0], [624.0, 2.0], [619.0, 2.0], [618.0, 2.0], [665.0, 2.0], [644.0, 1.0], [653.0, 1.0], [646.0, 2.0], [667.0, 2.0], [660.0, 2.0], [656.0, 2.0], [662.0, 2.0], [654.0, 2.0], [649.0, 2.0], [671.0, 2.0], [684.0, 2.0], [691.0, 1.0], [680.0, 2.0], [683.0, 2.0], [694.0, 2.0], [679.0, 2.0], [700.0, 2.0], [692.0, 2.0], [675.0, 2.0], [682.0, 2.0], [720.0, 2.0], [724.0, 2.0], [710.0, 2.0], [726.0, 2.0], [721.0, 2.0], [713.0, 2.0], [745.0, 2.0], [740.0, 2.0], [788.0, 2.0]], "isOverall": false, "label": "Successes", "isController": false}], "supportsControllersDiscrimination": false, "granularity": 1000, "maxX": 788.0, "title": "Response Time Vs Request"}},
    getOptions: function() {
        return {
            series: {
                lines: {
                    show: false
                },
                points: {
                    show: true
                }
            },
            xaxis: {
                axisLabel: "Global number of requests per second",
                axisLabelUseCanvas: true,
                axisLabelFontSizePixels: 12,
                axisLabelFontFamily: 'Verdana, Arial',
                axisLabelPadding: 20,
            },
            yaxis: {
                axisLabel: "Median Response Time in ms",
                axisLabelUseCanvas: true,
                axisLabelFontSizePixels: 12,
                axisLabelFontFamily: 'Verdana, Arial',
                axisLabelPadding: 20,
            },
            legend: {
                noColumns: 2,
                show: true,
                container: '#legendResponseTimeVsRequest'
            },
            selection: {
                mode: 'xy'
            },
            grid: {
                hoverable: true // IMPORTANT! this is needed for tooltip to work
            },
            tooltip: true,
            tooltipOpts: {
                content: "%s : Median response time at %x req/s was %y ms"
            },
            colors: ["#9ACD32", "#FF6347"]
        };
    },
    createGraph: function () {
        var data = this.data;
        var dataset = prepareData(data.result.series, $("#choicesResponseTimeVsRequest"));
        var options = this.getOptions();
        prepareOptions(options, data);
        $.plot($("#flotResponseTimeVsRequest"), dataset, options);
        // setup overview
        $.plot($("#overviewResponseTimeVsRequest"), dataset, prepareOverviewOptions(options));

    }
};

// Response Time vs Request
function refreshResponseTimeVsRequest() {
    var infos = responseTimeVsRequestInfos;
    prepareSeries(infos.data);
    if (isGraph($("#flotResponseTimeVsRequest"))){
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesResponseTimeVsRequest");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotResponseTimeVsRequest", "#overviewResponseTimeVsRequest");
        $('#footerResponseRimeVsRequest .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};


var latenciesVsRequestInfos = {
    data: {"result": {"minY": 1.0, "minX": 51.0, "maxY": 4.0, "series": [{"data": [[51.0, 2.0], [60.0, 2.0], [70.0, 2.0], [77.0, 2.0], [81.0, 2.0], [80.0, 2.0], [90.0, 2.0], [89.0, 2.0], [100.0, 2.0], [102.0, 2.0], [105.0, 2.0], [110.0, 1.0], [113.0, 2.0], [116.0, 2.0], [120.0, 2.0], [123.0, 2.0], [126.0, 2.0], [129.0, 1.0], [130.0, 2.0], [131.0, 1.0], [140.0, 1.0], [147.0, 1.0], [150.0, 1.0], [153.0, 2.0], [156.0, 2.0], [158.0, 1.0], [160.0, 1.0], [166.0, 1.0], [165.0, 1.0], [170.0, 2.0], [175.0, 2.0], [169.0, 1.0], [180.0, 1.0], [179.0, 1.0], [183.0, 2.0], [181.0, 1.0], [190.0, 1.0], [184.0, 2.0], [199.0, 1.0], [195.0, 1.0], [198.0, 1.0], [200.0, 1.0], [205.0, 1.0], [206.0, 1.0], [204.0, 1.0], [207.0, 2.0], [202.0, 1.0], [203.0, 1.0], [201.0, 1.0], [211.0, 1.0], [210.0, 1.0], [212.0, 1.0], [209.0, 2.0], [215.0, 1.0], [220.0, 1.0], [223.0, 2.0], [217.0, 2.0], [222.0, 1.0], [216.0, 1.0], [230.0, 1.0], [224.0, 1.0], [226.0, 1.0], [225.0, 2.0], [231.0, 1.0], [227.0, 1.0], [237.0, 1.0], [233.0, 2.0], [234.0, 1.0], [232.0, 1.0], [235.0, 2.0], [236.0, 1.0], [240.0, 1.0], [244.0, 1.0], [241.0, 2.0], [247.0, 1.0], [250.0, 1.0], [249.0, 2.0], [251.0, 1.0], [253.0, 2.0], [261.0, 1.0], [259.0, 2.0], [260.0, 2.0], [270.0, 2.0], [266.0, 2.0], [262.0, 2.0], [269.0, 1.0], [280.0, 2.0], [272.0, 1.0], [281.0, 1.0], [283.0, 2.0], [287.0, 1.0], [273.0, 4.0], [290.0, 1.0], [288.0, 2.0], [300.0, 1.0], [292.0, 2.0], [299.0, 2.0], [297.0, 1.0], [295.0, 1.0], [307.0, 1.0], [318.0, 2.0], [308.0, 1.0], [310.0, 1.0], [306.0, 1.0], [316.0, 1.0], [311.0, 1.0], [305.0, 2.0], [315.0, 2.0], [313.0, 1.0], [335.0, 1.0], [330.0, 1.0], [322.0, 1.0], [320.0, 1.0], [328.0, 2.0], [327.0, 1.0], [324.0, 1.0], [332.0, 1.0], [329.0, 1.0], [323.0, 1.0], [340.0, 2.0], [338.0, 1.0], [336.0, 1.0], [350.0, 2.0], [343.0, 1.0], [345.0, 2.0], [365.0, 1.0], [366.0, 1.0], [357.0, 1.0], [360.0, 1.0], [353.0, 2.0], [355.0, 2.0], [364.0, 1.0], [359.0, 2.0], [352.0, 1.0], [354.0, 1.0], [363.0, 1.0], [361.0, 2.0], [375.0, 2.0], [380.0, 1.0], [370.0, 1.0], [379.0, 1.0], [368.0, 2.0], [382.0, 2.0], [381.0, 1.0], [387.0, 1.0], [395.0, 2.0], [394.0, 1.0], [393.0, 1.0], [388.0, 1.0], [392.0, 2.0], [399.0, 2.0], [385.0, 1.0], [389.0, 2.0], [390.0, 1.0], [391.0, 1.0], [400.0, 1.0], [406.0, 2.0], [403.0, 1.0], [410.0, 2.0], [414.0, 2.0], [409.0, 2.0], [405.0, 2.0], [407.0, 1.0], [408.0, 1.0], [419.0, 2.0], [422.0, 1.0], [420.0, 2.0], [427.0, 1.0], [423.0, 2.0], [431.0, 1.0], [424.0, 1.0], [425.0, 1.0], [426.0, 2.0], [430.0, 2.0], [428.0, 2.0], [429.0, 1.0], [444.0, 1.0], [432.0, 2.0], [440.0, 2.0], [435.0, 2.0], [442.0, 2.0], [446.0, 1.0], [433.0, 2.0], [436.0, 2.0], [439.0, 2.0], [447.0, 1.0], [449.0, 2.0], [460.0, 2.0], [455.0, 1.0], [461.0, 1.0], [453.0, 2.0], [459.0, 2.0], [452.0, 2.0], [450.0, 1.0], [458.0, 1.0], [476.0, 1.0], [475.0, 2.0], [468.0, 1.0], [470.0, 1.0], [478.0, 2.0], [474.0, 1.0], [465.0, 2.0], [467.0, 2.0], [479.0, 2.0], [494.0, 2.0], [482.0, 2.0], [489.0, 2.0], [480.0, 2.0], [490.0, 2.0], [487.0, 2.0], [486.0, 2.0], [493.0, 2.0], [495.0, 1.0], [488.0, 2.0], [499.0, 3.0], [498.0, 2.0], [505.0, 2.0], [503.0, 2.0], [497.0, 1.0], [510.0, 2.0], [509.0, 2.0], [496.0, 2.0], [500.0, 2.0], [507.0, 1.0], [519.0, 2.0], [532.0, 2.0], [535.0, 2.0], [531.0, 2.0], [530.0, 2.0], [514.0, 2.0], [517.0, 2.0], [516.0, 2.0], [515.0, 2.0], [518.0, 1.0], [543.0, 2.0], [520.0, 1.0], [540.0, 2.0], [541.0, 1.0], [536.0, 2.0], [521.0, 2.0], [525.0, 1.0], [523.0, 2.0], [547.0, 1.0], [550.0, 2.0], [568.0, 2.0], [549.0, 2.0], [548.0, 2.0], [552.0, 1.0], [554.0, 2.0], [566.0, 1.0], [564.0, 2.0], [563.0, 2.0], [560.0, 2.0], [574.0, 2.0], [570.0, 2.0], [571.0, 2.0], [572.0, 2.0], [569.0, 2.0], [553.0, 2.0], [556.0, 2.0], [557.0, 2.0], [555.0, 2.0], [544.0, 2.0], [546.0, 2.0], [545.0, 2.0], [559.0, 2.0], [558.0, 2.0], [593.0, 1.0], [600.0, 2.0], [585.0, 2.0], [584.0, 2.0], [587.0, 2.0], [589.0, 2.0], [590.0, 2.0], [596.0, 2.0], [597.0, 2.0], [606.0, 2.0], [604.0, 2.0], [602.0, 2.0], [605.0, 2.0], [591.0, 2.0], [582.0, 2.0], [579.0, 2.0], [594.0, 2.0], [592.0, 2.0], [607.0, 2.0], [633.0, 2.0], [636.0, 2.0], [638.0, 4.0], [610.0, 2.0], [615.0, 2.0], [632.0, 2.0], [613.0, 2.0], [614.0, 2.0], [637.0, 2.0], [620.0, 2.0], [609.0, 2.0], [635.0, 2.0], [634.0, 2.0], [630.0, 2.0], [626.0, 2.0], [627.0, 2.0], [631.0, 2.0], [639.0, 2.0], [624.0, 2.0], [619.0, 2.0], [618.0, 2.0], [665.0, 2.0], [644.0, 1.0], [653.0, 1.0], [646.0, 2.0], [667.0, 2.0], [660.0, 2.0], [656.0, 2.0], [662.0, 2.0], [654.0, 2.0], [649.0, 2.0], [671.0, 2.0], [684.0, 2.0], [691.0, 1.0], [680.0, 2.0], [683.0, 2.0], [694.0, 2.0], [679.0, 2.0], [700.0, 2.0], [692.0, 2.0], [675.0, 2.0], [682.0, 2.0], [720.0, 2.0], [724.0, 2.0], [710.0, 2.0], [726.0, 2.0], [721.0, 2.0], [713.0, 2.0], [745.0, 2.0], [740.0, 2.0], [788.0, 2.0]], "isOverall": false, "label": "Successes", "isController": false}], "supportsControllersDiscrimination": false, "granularity": 1000, "maxX": 788.0, "title": "Latencies Vs Request"}},
    getOptions: function() {
        return{
            series: {
                lines: {
                    show: false
                },
                points: {
                    show: true
                }
            },
            xaxis: {
                axisLabel: "Global number of requests per second",
                axisLabelUseCanvas: true,
                axisLabelFontSizePixels: 12,
                axisLabelFontFamily: 'Verdana, Arial',
                axisLabelPadding: 20,
            },
            yaxis: {
                axisLabel: "Median Latency in ms",
                axisLabelUseCanvas: true,
                axisLabelFontSizePixels: 12,
                axisLabelFontFamily: 'Verdana, Arial',
                axisLabelPadding: 20,
            },
            legend: { noColumns: 2,show: true, container: '#legendLatencyVsRequest' },
            selection: {
                mode: 'xy'
            },
            grid: {
                hoverable: true // IMPORTANT! this is needed for tooltip to work
            },
            tooltip: true,
            tooltipOpts: {
                content: "%s : Median Latency time at %x req/s was %y ms"
            },
            colors: ["#9ACD32", "#FF6347"]
        };
    },
    createGraph: function () {
        var data = this.data;
        var dataset = prepareData(data.result.series, $("#choicesLatencyVsRequest"));
        var options = this.getOptions();
        prepareOptions(options, data);
        $.plot($("#flotLatenciesVsRequest"), dataset, options);
        // setup overview
        $.plot($("#overviewLatenciesVsRequest"), dataset, prepareOverviewOptions(options));
    }
};

// Latencies vs Request
function refreshLatenciesVsRequest() {
        var infos = latenciesVsRequestInfos;
        prepareSeries(infos.data);
        if(isGraph($("#flotLatenciesVsRequest"))){
            infos.createGraph();
        }else{
            var choiceContainer = $("#choicesLatencyVsRequest");
            createLegend(choiceContainer, infos);
            infos.createGraph();
            setGraphZoomable("#flotLatenciesVsRequest", "#overviewLatenciesVsRequest");
            $('#footerLatenciesVsRequest .legendColorBox > div').each(function(i){
                $(this).clone().prependTo(choiceContainer.find("li").eq(i));
            });
        }
};

var hitsPerSecondInfos = {
        data: {"result": {"minY": 11.5, "minX": 1.79675376E12, "maxY": 641.0, "series": [{"data": [[1.79675382E12, 217.8], [1.79675399E12, 301.7], [1.79675408E12, 377.0], [1.79675425E12, 470.2], [1.7967539E12, 202.9], [1.79675407E12, 435.0], [1.79675416E12, 509.7], [1.79675433E12, 641.0], [1.79675383E12, 216.2], [1.79675392E12, 278.8], [1.79675409E12, 428.2], [1.79675426E12, 479.0], [1.79675391E12, 278.3], [1.796754E12, 308.0], [1.79675417E12, 489.8], [1.79675434E12, 598.0], [1.79675397E12, 324.9], [1.79675414E12, 388.0], [1.7967538E12, 195.0], [1.79675431E12, 591.9], [1.79675388E12, 181.3], [1.79675405E12, 398.0], [1.79675422E12, 486.3], [1.79675439E12, 11.5], [1.79675381E12, 195.0], [1.79675398E12, 304.3], [1.79675415E12, 493.5], [1.79675424E12, 480.7], [1.79675389E12, 194.7], [1.79675406E12, 437.0], [1.79675423E12, 562.1], [1.79675432E12, 606.2], [1.79675412E12, 364.3], [1.79675429E12, 620.6], [1.79675378E12, 95.8], [1.79675395E12, 299.1], [1.7967542E12, 507.5], [1.79675437E12, 583.1], [1.79675386E12, 163.0], [1.79675403E12, 340.0], [1.79675396E12, 332.0], [1.79675413E12, 409.4], [1.7967543E12, 572.1], [1.79675379E12, 201.0], [1.79675404E12, 429.0], [1.79675421E12, 512.7], [1.79675438E12, 611.6], [1.79675387E12, 208.0], [1.79675393E12, 287.0], [1.7967541E12, 386.8], [1.79675376E12, 102.0], [1.79675427E12, 563.6], [1.79675401E12, 281.0], [1.79675418E12, 487.0], [1.79675384E12, 222.0], [1.79675435E12, 599.8], [1.79675428E12, 626.7], [1.79675377E12, 99.2], [1.79675394E12, 297.0], [1.79675411E12, 405.3], [1.79675436E12, 594.9], [1.79675385E12, 195.0], [1.79675402E12, 309.0], [1.79675419E12, 512.5]], "isOverall": false, "label": "hitsPerSecond", "isController": false}], "supportsControllersDiscrimination": false, "granularity": 10000, "maxX": 1.79675439E12, "title": "Hits Per Second"}},
        getOptions: function() {
            return {
                series: {
                    lines: {
                        show: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    mode: "time",
                    timeformat: getTimeFormat(this.data.result.granularity),
                    axisLabel: getElapsedTimeLabel(this.data.result.granularity),
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Number of hits / sec",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20
                },
                legend: {
                    noColumns: 2,
                    show: true,
                    container: "#legendHitsPerSecond"
                },
                selection: {
                    mode : 'xy'
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s at %x was %y.2 hits/sec"
                }
            };
        },
        createGraph: function createGraph() {
            var data = this.data;
            var dataset = prepareData(data.result.series, $("#choicesHitsPerSecond"));
            var options = this.getOptions();
            prepareOptions(options, data);
            $.plot($("#flotHitsPerSecond"), dataset, options);
            // setup overview
            $.plot($("#overviewHitsPerSecond"), dataset, prepareOverviewOptions(options));
        }
};

// Hits per second
function refreshHitsPerSecond(fixTimestamps) {
    var infos = hitsPerSecondInfos;
    prepareSeries(infos.data);
    if(fixTimestamps) {
        fixTimeStamps(infos.data.result.series, 0);
    }
    if (isGraph($("#flotHitsPerSecond"))){
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesHitsPerSecond");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotHitsPerSecond", "#overviewHitsPerSecond");
        $('#footerHitsPerSecond .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
}

var codesPerSecondInfos = {
        data: {"result": {"minY": 11.6, "minX": 1.79675376E12, "maxY": 641.1, "series": [{"data": [[1.79675382E12, 217.5], [1.79675399E12, 301.8], [1.79675408E12, 376.9], [1.79675425E12, 470.3], [1.7967539E12, 202.8], [1.79675407E12, 435.3], [1.79675416E12, 509.7], [1.79675433E12, 641.1], [1.79675383E12, 216.5], [1.79675392E12, 279.5], [1.79675409E12, 428.3], [1.79675426E12, 479.0], [1.79675391E12, 277.7], [1.796754E12, 308.0], [1.79675417E12, 489.7], [1.79675434E12, 598.0], [1.79675397E12, 325.0], [1.79675414E12, 388.0], [1.7967538E12, 195.0], [1.79675431E12, 591.7], [1.79675388E12, 181.1], [1.79675405E12, 398.0], [1.79675422E12, 486.5], [1.79675439E12, 11.6], [1.79675381E12, 195.0], [1.79675398E12, 304.2], [1.79675415E12, 493.4], [1.79675424E12, 480.7], [1.79675389E12, 194.9], [1.79675406E12, 436.7], [1.79675423E12, 562.0], [1.79675432E12, 606.3], [1.79675412E12, 364.5], [1.79675429E12, 620.3], [1.79675378E12, 95.9], [1.79675395E12, 299.0], [1.7967542E12, 507.7], [1.79675437E12, 583.3], [1.79675386E12, 163.0], [1.79675403E12, 340.0], [1.79675396E12, 332.0], [1.79675413E12, 409.6], [1.7967543E12, 572.3], [1.79675379E12, 201.0], [1.79675404E12, 429.0], [1.79675421E12, 512.5], [1.79675438E12, 611.8], [1.79675387E12, 208.0], [1.79675393E12, 287.0], [1.7967541E12, 386.8], [1.79675376E12, 102.0], [1.79675427E12, 563.3], [1.79675401E12, 281.0], [1.79675418E12, 487.2], [1.79675384E12, 222.0], [1.79675435E12, 599.8], [1.79675428E12, 627.0], [1.79675377E12, 99.1], [1.79675394E12, 297.0], [1.79675411E12, 404.9], [1.79675436E12, 594.5], [1.79675385E12, 195.0], [1.79675402E12, 309.0], [1.79675419E12, 512.3]], "isOverall": false, "label": "202", "isController": false}], "supportsControllersDiscrimination": false, "granularity": 10000, "maxX": 1.79675439E12, "title": "Codes Per Second"}},
        getOptions: function(){
            return {
                series: {
                    lines: {
                        show: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    mode: "time",
                    timeformat: getTimeFormat(this.data.result.granularity),
                    axisLabel: getElapsedTimeLabel(this.data.result.granularity),
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Number of responses / sec",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                legend: {
                    noColumns: 2,
                    show: true,
                    container: "#legendCodesPerSecond"
                },
                selection: {
                    mode: 'xy'
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "Number of Response Codes %s at %x was %y.2 responses / sec"
                }
            };
        },
    createGraph: function() {
        var data = this.data;
        var dataset = prepareData(data.result.series, $("#choicesCodesPerSecond"));
        var options = this.getOptions();
        prepareOptions(options, data);
        $.plot($("#flotCodesPerSecond"), dataset, options);
        // setup overview
        $.plot($("#overviewCodesPerSecond"), dataset, prepareOverviewOptions(options));
    }
};

// Codes per second
function refreshCodesPerSecond(fixTimestamps) {
    var infos = codesPerSecondInfos;
    prepareSeries(infos.data);
    if(fixTimestamps) {
        fixTimeStamps(infos.data.result.series, 0);
    }
    if(isGraph($("#flotCodesPerSecond"))){
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesCodesPerSecond");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotCodesPerSecond", "#overviewCodesPerSecond");
        $('#footerCodesPerSecond .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};

var transactionsPerSecondInfos = {
        data: {"result": {"minY": 11.6, "minX": 1.79675376E12, "maxY": 641.1, "series": [{"data": [[1.79675382E12, 217.5], [1.79675399E12, 301.8], [1.79675408E12, 376.9], [1.79675425E12, 470.3], [1.7967539E12, 202.8], [1.79675407E12, 435.3], [1.79675416E12, 509.7], [1.79675433E12, 641.1], [1.79675383E12, 216.5], [1.79675392E12, 279.5], [1.79675409E12, 428.3], [1.79675426E12, 479.0], [1.79675391E12, 277.7], [1.796754E12, 308.0], [1.79675417E12, 489.7], [1.79675434E12, 598.0], [1.79675397E12, 325.0], [1.79675414E12, 388.0], [1.7967538E12, 195.0], [1.79675431E12, 591.7], [1.79675388E12, 181.1], [1.79675405E12, 398.0], [1.79675422E12, 486.5], [1.79675439E12, 11.6], [1.79675381E12, 195.0], [1.79675398E12, 304.2], [1.79675415E12, 493.4], [1.79675424E12, 480.7], [1.79675389E12, 194.9], [1.79675406E12, 436.7], [1.79675423E12, 562.0], [1.79675432E12, 606.3], [1.79675412E12, 364.5], [1.79675429E12, 620.3], [1.79675378E12, 95.9], [1.79675395E12, 299.0], [1.7967542E12, 507.7], [1.79675437E12, 583.3], [1.79675386E12, 163.0], [1.79675403E12, 340.0], [1.79675396E12, 332.0], [1.79675413E12, 409.6], [1.7967543E12, 572.3], [1.79675379E12, 201.0], [1.79675404E12, 429.0], [1.79675421E12, 512.5], [1.79675438E12, 611.8], [1.79675387E12, 208.0], [1.79675393E12, 287.0], [1.7967541E12, 386.8], [1.79675376E12, 102.0], [1.79675427E12, 563.3], [1.79675401E12, 281.0], [1.79675418E12, 487.2], [1.79675384E12, 222.0], [1.79675435E12, 599.8], [1.79675428E12, 627.0], [1.79675377E12, 99.1], [1.79675394E12, 297.0], [1.79675411E12, 404.9], [1.79675436E12, 594.5], [1.79675385E12, 195.0], [1.79675402E12, 309.0], [1.79675419E12, 512.3]], "isOverall": false, "label": "POST /review-success", "isController": false}], "supportsControllersDiscrimination": true, "granularity": 10000, "maxX": 1.79675439E12, "title": "Transactions Per Second"}},
        getOptions: function(){
            return {
                series: {
                    lines: {
                        show: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    mode: "time",
                    timeformat: getTimeFormat(this.data.result.granularity),
                    axisLabel: getElapsedTimeLabel(this.data.result.granularity),
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Number of transactions / sec",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20
                },
                legend: {
                    noColumns: 2,
                    show: true,
                    container: "#legendTransactionsPerSecond"
                },
                selection: {
                    mode: 'xy'
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s at %x was %y transactions / sec"
                }
            };
        },
    createGraph: function () {
        var data = this.data;
        var dataset = prepareData(data.result.series, $("#choicesTransactionsPerSecond"));
        var options = this.getOptions();
        prepareOptions(options, data);
        $.plot($("#flotTransactionsPerSecond"), dataset, options);
        // setup overview
        $.plot($("#overviewTransactionsPerSecond"), dataset, prepareOverviewOptions(options));
    }
};

// Transactions per second
function refreshTransactionsPerSecond(fixTimestamps) {
    var infos = transactionsPerSecondInfos;
    prepareSeries(infos.data);
    if(infos.data.result.series.length == 0) {
        setEmptyGraph("#bodyTransactionsPerSecond");
        return;
    }
    if(fixTimestamps) {
        fixTimeStamps(infos.data.result.series, 0);
    }
    if(isGraph($("#flotTransactionsPerSecond"))){
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesTransactionsPerSecond");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotTransactionsPerSecond", "#overviewTransactionsPerSecond");
        $('#footerTransactionsPerSecond .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};

var totalTPSInfos = {
        data: {"result": {"minY": 11.6, "minX": 1.79675376E12, "maxY": 641.1, "series": [{"data": [[1.79675382E12, 217.5], [1.79675399E12, 301.8], [1.79675408E12, 376.9], [1.79675425E12, 470.3], [1.7967539E12, 202.8], [1.79675407E12, 435.3], [1.79675416E12, 509.7], [1.79675433E12, 641.1], [1.79675383E12, 216.5], [1.79675392E12, 279.5], [1.79675409E12, 428.3], [1.79675426E12, 479.0], [1.79675391E12, 277.7], [1.796754E12, 308.0], [1.79675417E12, 489.7], [1.79675434E12, 598.0], [1.79675397E12, 325.0], [1.79675414E12, 388.0], [1.7967538E12, 195.0], [1.79675431E12, 591.7], [1.79675388E12, 181.1], [1.79675405E12, 398.0], [1.79675422E12, 486.5], [1.79675439E12, 11.6], [1.79675381E12, 195.0], [1.79675398E12, 304.2], [1.79675415E12, 493.4], [1.79675424E12, 480.7], [1.79675389E12, 194.9], [1.79675406E12, 436.7], [1.79675423E12, 562.0], [1.79675432E12, 606.3], [1.79675412E12, 364.5], [1.79675429E12, 620.3], [1.79675378E12, 95.9], [1.79675395E12, 299.0], [1.7967542E12, 507.7], [1.79675437E12, 583.3], [1.79675386E12, 163.0], [1.79675403E12, 340.0], [1.79675396E12, 332.0], [1.79675413E12, 409.6], [1.7967543E12, 572.3], [1.79675379E12, 201.0], [1.79675404E12, 429.0], [1.79675421E12, 512.5], [1.79675438E12, 611.8], [1.79675387E12, 208.0], [1.79675393E12, 287.0], [1.7967541E12, 386.8], [1.79675376E12, 102.0], [1.79675427E12, 563.3], [1.79675401E12, 281.0], [1.79675418E12, 487.2], [1.79675384E12, 222.0], [1.79675435E12, 599.8], [1.79675428E12, 627.0], [1.79675377E12, 99.1], [1.79675394E12, 297.0], [1.79675411E12, 404.9], [1.79675436E12, 594.5], [1.79675385E12, 195.0], [1.79675402E12, 309.0], [1.79675419E12, 512.3]], "isOverall": false, "label": "Transaction-success", "isController": false}, {"data": [], "isOverall": false, "label": "Transaction-failure", "isController": false}], "supportsControllersDiscrimination": true, "granularity": 10000, "maxX": 1.79675439E12, "title": "Total Transactions Per Second"}},
        getOptions: function(){
            return {
                series: {
                    lines: {
                        show: true
                    },
                    points: {
                        show: true
                    }
                },
                xaxis: {
                    mode: "time",
                    timeformat: getTimeFormat(this.data.result.granularity),
                    axisLabel: getElapsedTimeLabel(this.data.result.granularity),
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20,
                },
                yaxis: {
                    axisLabel: "Number of transactions / sec",
                    axisLabelUseCanvas: true,
                    axisLabelFontSizePixels: 12,
                    axisLabelFontFamily: 'Verdana, Arial',
                    axisLabelPadding: 20
                },
                legend: {
                    noColumns: 2,
                    show: true,
                    container: "#legendTotalTPS"
                },
                selection: {
                    mode: 'xy'
                },
                grid: {
                    hoverable: true // IMPORTANT! this is needed for tooltip to
                                    // work
                },
                tooltip: true,
                tooltipOpts: {
                    content: "%s at %x was %y transactions / sec"
                },
                colors: ["#9ACD32", "#FF6347"]
            };
        },
    createGraph: function () {
        var data = this.data;
        var dataset = prepareData(data.result.series, $("#choicesTotalTPS"));
        var options = this.getOptions();
        prepareOptions(options, data);
        $.plot($("#flotTotalTPS"), dataset, options);
        // setup overview
        $.plot($("#overviewTotalTPS"), dataset, prepareOverviewOptions(options));
    }
};

// Total Transactions per second
function refreshTotalTPS(fixTimestamps) {
    var infos = totalTPSInfos;
    // We want to ignore seriesFilter
    prepareSeries(infos.data, false, true);
    if(fixTimestamps) {
        fixTimeStamps(infos.data.result.series, 0);
    }
    if(isGraph($("#flotTotalTPS"))){
        infos.createGraph();
    }else{
        var choiceContainer = $("#choicesTotalTPS");
        createLegend(choiceContainer, infos);
        infos.createGraph();
        setGraphZoomable("#flotTotalTPS", "#overviewTotalTPS");
        $('#footerTotalTPS .legendColorBox > div').each(function(i){
            $(this).clone().prependTo(choiceContainer.find("li").eq(i));
        });
    }
};

// Collapse the graph matching the specified DOM element depending the collapsed
// status
function collapse(elem, collapsed){
    if(collapsed){
        $(elem).parent().find(".fa-chevron-up").removeClass("fa-chevron-up").addClass("fa-chevron-down");
    } else {
        $(elem).parent().find(".fa-chevron-down").removeClass("fa-chevron-down").addClass("fa-chevron-up");
        if (elem.id == "bodyBytesThroughputOverTime") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshBytesThroughputOverTime(true);
            }
            document.location.href="#bytesThroughputOverTime";
        } else if (elem.id == "bodyLatenciesOverTime") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshLatenciesOverTime(true);
            }
            document.location.href="#latenciesOverTime";
        } else if (elem.id == "bodyCustomGraph") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshCustomGraph(true);
            }
            document.location.href="#responseCustomGraph";
        } else if (elem.id == "bodyConnectTimeOverTime") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshConnectTimeOverTime(true);
            }
            document.location.href="#connectTimeOverTime";
        } else if (elem.id == "bodyResponseTimePercentilesOverTime") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshResponseTimePercentilesOverTime(true);
            }
            document.location.href="#responseTimePercentilesOverTime";
        } else if (elem.id == "bodyResponseTimeDistribution") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshResponseTimeDistribution();
            }
            document.location.href="#responseTimeDistribution" ;
        } else if (elem.id == "bodySyntheticResponseTimeDistribution") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshSyntheticResponseTimeDistribution();
            }
            document.location.href="#syntheticResponseTimeDistribution" ;
        } else if (elem.id == "bodyActiveThreadsOverTime") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshActiveThreadsOverTime(true);
            }
            document.location.href="#activeThreadsOverTime";
        } else if (elem.id == "bodyTimeVsThreads") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshTimeVsThreads();
            }
            document.location.href="#timeVsThreads" ;
        } else if (elem.id == "bodyCodesPerSecond") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshCodesPerSecond(true);
            }
            document.location.href="#codesPerSecond";
        } else if (elem.id == "bodyTransactionsPerSecond") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshTransactionsPerSecond(true);
            }
            document.location.href="#transactionsPerSecond";
        } else if (elem.id == "bodyTotalTPS") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshTotalTPS(true);
            }
            document.location.href="#totalTPS";
        } else if (elem.id == "bodyResponseTimeVsRequest") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshResponseTimeVsRequest();
            }
            document.location.href="#responseTimeVsRequest";
        } else if (elem.id == "bodyLatenciesVsRequest") {
            if (isGraph($(elem).find('.flot-chart-content')) == false) {
                refreshLatenciesVsRequest();
            }
            document.location.href="#latencyVsRequest";
        }
    }
}

/*
 * Activates or deactivates all series of the specified graph (represented by id parameter)
 * depending on checked argument.
 */
function toggleAll(id, checked){
    var placeholder = document.getElementById(id);

    var cases = $(placeholder).find(':checkbox');
    cases.prop('checked', checked);
    $(cases).parent().children().children().toggleClass("legend-disabled", !checked);

    var choiceContainer;
    if ( id == "choicesBytesThroughputOverTime"){
        choiceContainer = $("#choicesBytesThroughputOverTime");
        refreshBytesThroughputOverTime(false);
    } else if(id == "choicesResponseTimesOverTime"){
        choiceContainer = $("#choicesResponseTimesOverTime");
        refreshResponseTimeOverTime(false);
    }else if(id == "choicesResponseCustomGraph"){
        choiceContainer = $("#choicesResponseCustomGraph");
        refreshCustomGraph(false);
    } else if ( id == "choicesLatenciesOverTime"){
        choiceContainer = $("#choicesLatenciesOverTime");
        refreshLatenciesOverTime(false);
    } else if ( id == "choicesConnectTimeOverTime"){
        choiceContainer = $("#choicesConnectTimeOverTime");
        refreshConnectTimeOverTime(false);
    } else if ( id == "choicesResponseTimePercentilesOverTime"){
        choiceContainer = $("#choicesResponseTimePercentilesOverTime");
        refreshResponseTimePercentilesOverTime(false);
    } else if ( id == "choicesResponseTimePercentiles"){
        choiceContainer = $("#choicesResponseTimePercentiles");
        refreshResponseTimePercentiles();
    } else if(id == "choicesActiveThreadsOverTime"){
        choiceContainer = $("#choicesActiveThreadsOverTime");
        refreshActiveThreadsOverTime(false);
    } else if ( id == "choicesTimeVsThreads"){
        choiceContainer = $("#choicesTimeVsThreads");
        refreshTimeVsThreads();
    } else if ( id == "choicesSyntheticResponseTimeDistribution"){
        choiceContainer = $("#choicesSyntheticResponseTimeDistribution");
        refreshSyntheticResponseTimeDistribution();
    } else if ( id == "choicesResponseTimeDistribution"){
        choiceContainer = $("#choicesResponseTimeDistribution");
        refreshResponseTimeDistribution();
    } else if ( id == "choicesHitsPerSecond"){
        choiceContainer = $("#choicesHitsPerSecond");
        refreshHitsPerSecond(false);
    } else if(id == "choicesCodesPerSecond"){
        choiceContainer = $("#choicesCodesPerSecond");
        refreshCodesPerSecond(false);
    } else if ( id == "choicesTransactionsPerSecond"){
        choiceContainer = $("#choicesTransactionsPerSecond");
        refreshTransactionsPerSecond(false);
    } else if ( id == "choicesTotalTPS"){
        choiceContainer = $("#choicesTotalTPS");
        refreshTotalTPS(false);
    } else if ( id == "choicesResponseTimeVsRequest"){
        choiceContainer = $("#choicesResponseTimeVsRequest");
        refreshResponseTimeVsRequest();
    } else if ( id == "choicesLatencyVsRequest"){
        choiceContainer = $("#choicesLatencyVsRequest");
        refreshLatenciesVsRequest();
    }
    var color = checked ? "black" : "#818181";
    if(choiceContainer != null) {
        choiceContainer.find("label").each(function(){
            this.style.color = color;
        });
    }
}

