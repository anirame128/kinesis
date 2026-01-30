import sys
import os
from daytona import Daytona, DaytonaConfig

def run_simulation(command):
    # 1. Initialize with your API Key
    # If DAYTONA_API_KEY is in your .env, Daytona() will find it automatically.
    config = DaytonaConfig(api_key=os.getenv("DAYTONA_API_KEY"))
    daytona = Daytona(config=config)

    try:
        # 2. Create the Sandbox (defaults to debian-slim)
        print("🏗️  [Hands] Spinning up Daytona sandbox...")
        sandbox = daytona.create()
        
        try:
            # 3. Execute the Fix
            # The official 2026 SDK path is .process.exec()
            print(f"🛠️  [Hands] Testing fix: {command}")
            response = sandbox.process.exec(command)
            
            if response.exit_code == 0:
                print(f"✅ Fix verified in Daytona! Output: {response.result}")
            else:
                print(f"❌ Fix failed in simulation (Exit {response.exit_code}): {response.result}")
                
        finally:
            # 4. Cleanup (Always delete to save credits!)
            sandbox.delete()
            
    except Exception as e:
        print(f"❌ Daytona SDK Error: {str(e)}")

if __name__ == "__main__":
    if len(sys.argv) > 1:
        # Join args in case the command has spaces
        bash_cmd = " ".join(sys.argv[1:])
        run_simulation(bash_cmd)
    else:
        print("❌ No command provided to Python script.")