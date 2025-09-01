import pandas as pd
import matplotlib.pyplot as plt
import seaborn as sns
import os
from glob import glob

def plot_benchmark_results(csv_file):
    # Read benchmark results
    df = pd.read_csv(csv_file)
    
    # Convert string columns to numeric, handling any formatting
    numeric_columns = ['AvgLatency(ms)', 'SuccessRate(%)', 'MemoryUsed(MB)', 'CPUUsage(%)']
    for col in numeric_columns:
        df[col] = pd.to_numeric(df[col], errors='coerce')
    
    # Set style
    plt.style.use('seaborn')
    sns.set_palette("husl")
    
    # Create subplots
    fig, ((ax1, ax2), (ax3, ax4)) = plt.subplots(2, 2, figsize=(15, 12))
    
    # 1. Latency Comparison
    sns.barplot(x='Database', y='AvgLatency(ms)', hue='Operation', data=df, ax=ax1)
    ax1.set_title('Average Latency by Database and Operation')
    ax1.set_ylabel('Latency (ms)')
    ax1.tick_params(axis='x', rotation=45)
    
    # 2. Success Rate
    sns.barplot(x='Database', y='SuccessRate(%)', hue='Operation', data=df, ax=ax2)
    ax2.set_title('Success Rate by Database and Operation')
    ax2.set_ylabel('Success Rate (%)')
    ax2.tick_params(axis='x', rotation=45)
    
    # 3. Memory Usage
    sns.barplot(x='Database', y='MemoryUsed(MB)', hue='Operation', data=df, ax=ax3)
    ax3.set_title('Memory Usage by Database and Operation')
    ax3.set_ylabel('Memory Used (MB)')
    ax3.tick_params(axis='x', rotation=45)
    
    # 4. CPU Usage
    sns.barplot(x='Database', y='CPUUsage(%)', hue='Operation', data=df, ax=ax4)
    ax4.set_title('CPU Usage by Database and Operation')
    ax4.set_ylabel('CPU Usage (%)')
    ax4.tick_params(axis='x', rotation=45)
    
    # Adjust layout and save
    plt.tight_layout()
    plt.savefig('benchmark_results.png', dpi=300, bbox_inches='tight')
    plt.close()
    
def get_latest_results_file():
    files = glob('benchmark_results/benchmark_results_*.csv')
    return max(files, key=os.path.getctime)

if __name__ == "__main__":  
    plot_benchmark_results(get_latest_results_file())