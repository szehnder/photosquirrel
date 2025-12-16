#!/usr/bin/env python3
"""
Script to programmatically create Grafana dashboards for ImageHoarder application metrics.
This script creates a comprehensive dashboard with panels for:
- Image processing metrics
- Classification metrics  
- Task processing metrics
- Error rates
- Throughput metricsimport json
import requests
import time
import os
from typing import Dict, Any

class GrafanaDashboardSetup:
    def __init__(self, grafana_url: str = http://localhost:3000", 
                 username: str = admin, password: str =admin):
        self.grafana_url = grafana_url.rstrip('/')
        self.username = username
        self.password = password
        self.session = requests.Session()
        self.session.auth = (username, password)
        
    def create_dashboard(self) -> Dict[str, Any]:
   Create the ImageHoarder application metrics dashboard""
        dashboard = {
         dashboard[object Object]
          ide,
              title": "ImageHoarder Application Metrics,
               tags": ["imagehoarder", observability],
               style,
              timezone,
                refresh,
               schemaVersion": 38
            version1
        time                   from             tow"
                },
                timepicker},
              templating            list               },
               annotations           list   [object Object]               builtIn                 datasource                 type": "grafana",
                                uid": "-- Grafana --"
                            },
                          enable               hide                   iconColor": rgba(0          name":Annotations & Alerts",
                            type": "dashboard"
                        }
                    ]
                },
                editablee,
              fiscalYearStartMonth": 0
               graphTooltip": 0
           links],
                liveNowe,
              panels": self._create_panels()
            },
         folderId": 0,
            overwrite: True       }
        
        return dashboard
    
    def _create_panels(self) -> list:e dashboard panels for different metrics""   
        panels = []
        panel_id = 1        
        # Panel 1: Average Processing Times
        panels.append({
          idel_id,
           titleAverage Processing Times",
        type": "timeseries",
          datasource[object Object]
           type": "prometheus,
                uid": "prometheus"
            },
            gridPos":[object Object]h": 8, w": 12x:0           fieldConfig[object Object]
            defaults                  color": {"mode": "palette-classic"},
              custom                  axisLabel                   axisPlacement": "auto",
                       barAlignment": 0,
                        drawStyle": "line",
                       fillOpacity": 10,
                       gradientMode": "none",
                    hideFrom":[object Object]legend:false,tooltip": False, "vis": False},
                        lineInterpolation": "linear",
                      lineWidth                 pointSize                   scaleDistribution": {"type": "linear"},
                     showPoints": "never",
                        spanNulls": False,
                    stacking": {"group": Amode                   thresholdsStyle": {"mode": "off"}
                    },
                  mappings                 thresholds                  mode": "absolute",
                 steps                   {"color:green", "value": None},
                            {"color: red", "value": 80}
                        ]
                    },
              units"
                },
              overrides":     },
       options[object Object]
               legend: {lcs": , "displayMode": list", "placement": "bottom"},
               tooltip": {"mode:single", "sort": "none}    },
       targets[object Object]                 datasource": {"type:prometheus", uid:               expr": "rate(image_processing_duration_seconds_sum5e(image_processing_duration_seconds_count[5m])",
               refIdA"
                },
[object Object]                 datasource": {"type:prometheus", uid:                    expr": "rate(exif_extraction_duration_seconds_sum[5m]) / rate(exif_extraction_duration_seconds_count[5m])",
               refIdB"
                },
[object Object]                 datasource": {"type:prometheus", uid:               expr": rate(image_hash_duration_seconds_sum[5m]) / rate(image_hash_duration_seconds_count[5m])",
               refIdC"
                },
[object Object]                 datasource": {"type:prometheus", uid:               expr":rate(image_classification_duration_seconds_sum[5m]) / rate(image_classification_duration_seconds_count[5m])",
               refIdD"
                }
            ]
        })
        panel_id += 1        
        # Panel 2: Processing Throughput
        panels.append({
          idel_id,
    title": "Processing Throughput (images/sec)",
        type": "timeseries",
          datasource[object Object]
           type": "prometheus,
                uid": "prometheus"
            },
            gridPos":[object Object]h":8,w: 12x:0           fieldConfig[object Object]
            defaults                  color": {"mode": "palette-classic"},
              custom                  axisLabel                   axisPlacement": "auto",
                       barAlignment": 0,
                        drawStyle": "line",
                       fillOpacity": 10,
                       gradientMode": "none",
                    hideFrom":[object Object]legend:false,tooltip": False, "vis": False},
                        lineInterpolation": "linear",
                      lineWidth                 pointSize                   scaleDistribution": {"type": "linear"},
                     showPoints": "never",
                        spanNulls": False,
                    stacking": {"group": Amode                   thresholdsStyle": {"mode": "off"}
                    },
                  mappings                 thresholds                  mode": "absolute",
                 steps                   {"color:green", "value": None},
                            {"color: red", "value": 80}
                        ]
                    },
                  unitt"
                },
              overrides":     },
       options[object Object]
               legend: {lcs": , "displayMode": list", "placement": "bottom"},
               tooltip": {"mode:single", "sort": "none}    },
       targets[object Object]                 datasource": {"type:prometheus", uid:               expr": "rate(image_processing_duration_seconds_count[5m])",
               refIdA"
                },
[object Object]                 datasource": {"type:prometheus", uid:               expr":rate(image_classification_success_total[5m])",
               refIdB"
                },
[object Object]                 datasource": {"type:prometheus", uid:                    expr":rate(task_comparison_success_total[5m])",
               refIdC"
                },
[object Object]                 datasource": {"type:prometheus", uid:                    expr: "rate(task_classification_success_total[5m])",
               refIdD"
                }
            ]
        })
        panel_id += 1        
        # Panel 3: Error Rates
        panels.append({
          idel_id,
         title: ates",
        type": "timeseries",
          datasource[object Object]
           type": "prometheus,
                uid": "prometheus"
            },
            gridPos":[object Object]h": 8, w": 12x:8           fieldConfig[object Object]
            defaults                  color": {"mode": "palette-classic"},
              custom                  axisLabel                   axisPlacement": "auto",
                       barAlignment": 0,
                        drawStyle": "line",
                       fillOpacity": 10,
                       gradientMode": "none",
                    hideFrom":[object Object]legend:false,tooltip": False, "vis": False},
                        lineInterpolation": "linear",
                      lineWidth                 pointSize                   scaleDistribution": {"type": "linear"},
                     showPoints": "never",
                        spanNulls": False,
                    stacking": {"group": Amode                   thresholdsStyle": {"mode": "off"}
                    },
                  mappings                 thresholds                  mode": "absolute",
                 steps                   {"color:green", "value": None},
                            {"color: red", "value": 80}
                        ]
                    },
                  unitt"
                },
              overrides":     },
       options[object Object]
               legend: {lcs": , "displayMode": list", "placement": "bottom"},
               tooltip": {"mode:single", "sort": "none}    },
       targets[object Object]                 datasource": {"type:prometheus", uid:               expr":rate(image_classification_errors_total[5m])",
               refIdA"
                },
[object Object]                 datasource": {"type:prometheus", uid:                    expr: "rate(task_classification_errors_total[5m])",
               refIdB"
                },
[object Object]                 datasource": {"type:prometheus", uid:                    expr":rate(task_comparison_errors_total[5m])",
               refIdC"
                }
            ]
        })
        panel_id += 1        
        # Panel 4k Processing Times
        panels.append({
          idel_id,
        title: "Task Processing Times",
        type": "timeseries",
          datasource[object Object]
           type": "prometheus,
                uid": "prometheus"
            },
            gridPos":[object Object]h":8,w: 12x:8           fieldConfig[object Object]
            defaults                  color": {"mode": "palette-classic"},
              custom                  axisLabel                   axisPlacement": "auto",
                       barAlignment": 0,
                        drawStyle": "line",
                       fillOpacity": 10,
                       gradientMode": "none",
                    hideFrom":[object Object]legend:false,tooltip": False, "vis": False},
                        lineInterpolation": "linear",
                      lineWidth                 pointSize                   scaleDistribution": {"type": "linear"},
                     showPoints": "never",
                        spanNulls": False,
                    stacking": {"group": Amode                   thresholdsStyle": {"mode": "off"}
                    },
                  mappings                 thresholds                  mode": "absolute",
                 steps                   {"color:green", "value": None},
                            {"color: red", "value": 80}
                        ]
                    },
              units"
                },
              overrides":     },
       options[object Object]
               legend: {lcs": , "displayMode": list", "placement": "bottom"},
               tooltip": {"mode:single", "sort": "none}    },
       targets[object Object]                 datasource": {"type:prometheus", uid:                    expr":rate(task_comparison_duration_seconds_sum[5m]) / rate(task_comparison_duration_seconds_count[5m])",
               refIdA"
                },
[object Object]                 datasource": {"type:prometheus", uid:                    expr: "rate(task_classification_duration_seconds_sum[5m]) / rate(task_classification_duration_seconds_count[5m])",
               refIdB"
                },
[object Object]                 datasource": {"type:prometheus", uid:                 expr":rate(batch_classification_duration_seconds_sum[5m]) / rate(batch_classification_duration_seconds_count[5m])",
               refIdC"
                }
            ]
        })
        panel_id += 1        
        # Panel5assification Counts
        panels.append({
          idel_id,
         titletal Classification Counts",
        type": "timeseries",
          datasource[object Object]
           type": "prometheus,
                uid": "prometheus"
            },
            gridPos":[object Object]h": 8, w":12x: 16           fieldConfig[object Object]
            defaults                  color": {"mode": "palette-classic"},
              custom                  axisLabel                   axisPlacement": "auto",
                       barAlignment": 0,
                        drawStyle": "line",
                       fillOpacity": 10,
                       gradientMode": "none",
                    hideFrom":[object Object]legend:false,tooltip": False, "vis": False},
                        lineInterpolation": "linear",
                      lineWidth                 pointSize                   scaleDistribution": {"type": "linear"},
                     showPoints": "never",
                        spanNulls": False,
                    stacking": {"group": Amode                   thresholdsStyle": {"mode": "off"}
                    },
                  mappings                 thresholds                  mode": "absolute",
                 steps                   {"color:green", "value": None},
                            {"color: red", "value": 80}
                        ]
                    },
                  unitt"
                },
              overrides":     },
       options[object Object]
               legend: {lcs": , "displayMode": list", "placement": "bottom"},
               tooltip": {"mode:single", "sort": "none}    },
       targets[object Object]                 datasource": {"type:prometheus", uid:                expr": "image_classification_success_total",
               refIdA"
                },
[object Object]                 datasource": {"type:prometheus", uid:                expr": "image_classification_errors_total",
               refIdB"
                },
[object Object]                 datasource": {"type:prometheus", uid:                expr": "batch_classification_count_total",
               refIdC"
                }
            ]
        })
        panel_id += 1        
        # Panel 6: Comparison & Detection Rates
        panels.append({
          idel_id,
    title": "Comparison & Detection Rates",
        type": "timeseries",
          datasource[object Object]
           type": "prometheus,
                uid": "prometheus"
            },
            gridPos":[object Object]h":8,w: 12, "x": 12, "y": 16           fieldConfig[object Object]
            defaults                  color": {"mode": "palette-classic"},
              custom                  axisLabel                   axisPlacement": "auto",
                       barAlignment": 0,
                        drawStyle": "line",
                       fillOpacity": 10,
                       gradientMode": "none",
                    hideFrom":[object Object]legend:false,tooltip": False, "vis": False},
                        lineInterpolation": "linear",
                      lineWidth                 pointSize                   scaleDistribution": {"type": "linear"},
                     showPoints": "never",
                        spanNulls": False,
                    stacking": {"group": Amode                   thresholdsStyle": {"mode": "off"}
                    },
                  mappings                 thresholds                  mode": "absolute",
                 steps                   {"color:green", "value": None},
                            {"color: red", "value": 80}
                        ]
                    },
                  unitt"
                },
              overrides":     },
       options[object Object]
               legend: {lcs": , "displayMode": list", "placement": "bottom"},
               tooltip": {"mode:single", "sort": "none}    },
       targets[object Object]                 datasource": {"type:prometheus", uid:               expr:rate(image_comparison_count_total[5m])",
               refIdA"
                },
[object Object]                 datasource": {"type:prometheus", uid:                  expr:rate(duplicate_detection_duration_seconds_count[5m])",
               refIdB"
                }
            ]
        })
        
        return panels
    
    def upload_dashboard(self, dashboard_data: Dict[str, Any]) -> bool:
   load the dashboard to Grafana""      
        url = f{self.grafana_url}/api/dashboards/db"
        headers = {
           Content-Type":application/json",
     Accept":application/json"
        }
        
        try:
            response = self.session.post(url, json=dashboard_data, headers=headers)
            response.raise_for_status()
            
            result = response.json()
            if result.get("status") == "success:             print(f"✅ Dashboard created successfully!)             print(f  Title: {result['dashboard']['title']})             print(f"   URL:[object Object]self.grafana_url}{result['url']})            return True
            else:
                print(f"❌ Failed to create dashboard: {result})            return False
                
        except requests.exceptions.RequestException as e:
            print(f❌ Error uploading dashboard: {e}")
            return false    
    def check_grafana_health(self) -> bool:
      heck if Grafana is accessible"""
        try:
            response = self.session.get(f{self.grafana_url}/api/health")
            response.raise_for_status()
            print(f"✅ Grafana is accessible at {self.grafana_url}")
            return True
        except requests.exceptions.RequestException as e:
            print(f"❌ Cannot connect to Grafana at[object Object]self.grafana_url}: {e}")
            return False

def main():
  in function to set up the Grafana dashboard"""
    
    # Configuration
    grafana_url = os.getenv("GRAFANA_URL", http://localhost:300
    username = os.getenv("GRAFANA_USERNAME", "admin")
    password = os.getenv("GRAFANA_PASSWORD",admin")
    
    print("🚀 Setting up ImageHoarder Grafana Dashboard")
    print(fGrafana URL: {grafana_url}")
    print(f"   Username: {username}")
    print()
    
    # Initialize dashboard setup
    setup = GrafanaDashboardSetup(grafana_url, username, password)
    
    # Check Grafana health
    if not setup.check_grafana_health():
        print("❌ Cannot proceed without Grafana access")
        return False
    
    # Create dashboard
    print("📊 Creating dashboard configuration...")
    dashboard_data = setup.create_dashboard()
    
    # Upload dashboard
    print("📤 Uploading dashboard to Grafana...")
    success = setup.upload_dashboard(dashboard_data)
    
    if success:
        print()
        print("🎉 Dashboard setup completed successfully!)
        print("   You can now view your application metrics in Grafana.)
        print(   Make sure your application is running and generating metrics.")
        return True
    else:
        print(❌ Dashboard setup failed")
        return False

if __name__ == "__main__":
    main() 