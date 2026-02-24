# vmdev Usage Examples & Workflows

Real-world examples of how to use vmdev for common development scenarios.

## 🎯 Basic Workflows

### Workflow 1: Quick Python Project

**Scenario:** Start a new Python project with Claude Code

```bash
# Create VM with Python 3.11 and Claude Sonnet
vmdev create my-project --runtime python311 --ai claude-sonnet

# VM starts automatically with Zellij three-pane layout
# - Top pane: Your shell in ~/projects
# - Bottom-left: Available for tests/logs
# - Bottom-right: Available for docs/notes

# Inside VM, start working
cd projects/my-new-app
python -m venv venv
source venv/bin/activate
pip install -r requirements.txt

# Use Claude Code for development
claude code "create a FastAPI app with user authentication"

# Commit locally (push blocked from VM)
git add .
git commit -m "Initial FastAPI setup"

# Exit VM (Ctrl+D or type 'exit')
# VM stops automatically

# Later, restart VM
vmdev start my-project
# Automatically connects with Zellij, back to same state
```

---

### Workflow 2: Full-Stack Web Development

**Scenario:** Frontend (React) + Backend (Python FastAPI)

```bash
# Create VM with both Node.js and Python
vmdev create webapp \
  --runtime nodejs20,python311 \
  --ai claude-sonnet \
  --memory 6144

# Zellij layout perfect for full-stack:
# - Top: Run backend server
# - Bottom-left: Frontend dev server
# - Bottom-right: Git operations

# Inside VM:
# Top pane - Start backend
cd projects/myapp/backend
python -m venv venv
source venv/bin/activate
pip install fastapi uvicorn
uvicorn main:app --reload

# Bottom-left pane (Ctrl+p, then n) - Start frontend
cd projects/myapp/frontend
npm install
npm run dev

# Bottom-right pane - Git and Claude Code
claude chat "help me add authentication to both frontend and backend"
```

---

### Workflow 3: Multiple Projects, Different AI Providers

**Scenario:** Test same codebase with different AI models

```bash
# Project A - Use Claude Sonnet (fast iterations)
vmdev create projecta-sonnet \
  --runtime python311 \
  --ai claude-sonnet

# Project B - Use Claude Opus (complex problems)
vmdev create projectb-opus \
  --runtime python311 \
  --ai claude-opus

# Project C - Use OpenAI (comparison)
vmdev create projectc-openai \
  --runtime python311 \
  --ai openai-gpt4

# Now you have 3 isolated environments
# Each with different AI models
# All accessing same ~/projects folder

# Work in Project A
vmdev start projecta-sonnet
# ... develop with Sonnet ...
exit

# Switch to Project B
vmdev start projectb-opus
# ... same code, different AI model ...
exit

# Compare results across all three
```

---

### Workflow 4: Machine Learning Experiment

**Scenario:** ML project with heavy resource needs

```bash
# Create powerful VM for ML work
vmdev create ml-experiment \
  --runtime python312 \
  --ai claude-opus \
  --vcpu 8 \
  --memory 16384

# Inside VM
cd projects/ml-project

# Create virtual environment
python -m venv .venv
source .venv/bin/activate

# Install ML libraries
pip install torch transformers datasets

# Use Claude to help with model training
claude code "create a fine-tuning script for BERT on my dataset"

# Train model (long-running)
python train.py --epochs 10

# Commit results (but not large model files)
git add src/ results/metrics.json
git commit -m "Training run #5 - 95% accuracy"

# Exit and shut down when done
exit
vmdev stop ml-experiment
```

---

## 🎨 Advanced Workflows

### Workflow 5: Client Projects with Different Configs

**Scenario:** Multiple client projects, need isolated environments

```bash
# Client A - React + Node.js, Claude Sonnet
vmdev create client-acme \
  --runtime nodejs20 \
  --ai claude-sonnet \
  --skills ~/.vmdev/skills/acme-branding

# Client B - Python + Django, OpenAI
vmdev create client-beta \
  --runtime python311 \
  --ai openai-gpt4 \
  --skills ~/.vmdev/skills/beta-patterns

# Personal - Experiments, Local Ollama
vmdev create personal-sandbox \
  --runtime python312,nodejs20,bun \
  --ai ollama-local

# Switch between clients easily
vmdev start client-acme
# ... work on ACME project ...
vmdev stop client-acme

vmdev start client-beta
# ... work on Beta project ...
vmdev stop client-beta

# List all projects
vmdev list
# Shows: 3 VMs, different configs, all accessing ~/projects
```

---

### Workflow 6: Testing Environment Parity

**Scenario:** Ensure code works in different Python versions

```bash
# VM 1: Python 3.11
vmdev create test-py311 \
  --runtime python311 \
  --ai claude-sonnet

# VM 2: Python 3.12
vmdev create test-py312 \
  --runtime python312 \
  --ai claude-sonnet

# Test in both
vmdev start test-py311
cd projects/mylib
python -m pytest
exit

vmdev start test-py312
cd projects/mylib
python -m pytest
exit

# Compare results
vmdev logs test-py311
vmdev logs test-py312
```

---

### Workflow 7: Rapid Prototyping

**Scenario:** Quick experiments without polluting main environment

```bash
# Create throwaway VM
vmdev create experiment-2024-02-20 \
  --runtime python312,nodejs20 \
  --ai claude-opus

# Do crazy experiments
# - Try new libraries
# - Break things
# - Test ideas

# If experiment works, commit to git
git add . && git commit -m "Successful experiment X"

# If experiment fails, just delete VM
vmdev delete experiment-2024-02-20 --force

# Main environment untouched!
```

---

### Workflow 8: Team Collaboration

**Scenario:** Share VM configuration with team (not the VM itself)

```bash
# Create VM with specific config
vmdev create team-project \
  --runtime python311,nodejs20 \
  --ai claude-sonnet \
  --vcpu 4 \
  --memory 4096

# Export VM configuration
vmdev info team-project --export > team-vm-config.yaml

# Team member on their machine:
# 1. Install vmdev
# 2. Import config
vmdev create team-project --import team-vm-config.yaml

# Now everyone has identical development environment
# But isolated on their own machines
```

---

## 🔧 Maintenance Workflows

### Workflow 9: Update VM Dependencies

**Scenario:** Update packages in a VM without destroying it

```bash
# Update a running VM
vmdev update my-project

# Or rebuild from scratch (fresh start)
vmdev rebuild my-project

# Update all VMs at once
vmdev update --all
```

---

### Workflow 10: Cleanup Old VMs

**Scenario:** Free up resources

```bash
# List all VMs with usage info
vmdev list --detailed

# Delete VMs you don't need
vmdev delete old-experiment --force
vmdev delete test-vm-2024-01 --force

# Clean up build cache
vmdev clean

# Check freed space
vmdev doctor
```

---

## 🎯 Specific Use Cases

### Use Case: Podcast Preparation (Stefano's Workflow)

```bash
# Create VM optimized for podcast work
vmdev create podcast-prep \
  --runtime python311 \
  --ai claude-opus \
  --skills ~/.vmdev/skills/podcast-prep \
  --zellij three-pane-zai

# Inside VM:
# Top pane: zai-claude (auto-started for AI interview prep)
# Bottom-left: backlog board (auto-started)
# Bottom-right: Notes/research

# Research guest
claude research "Matteo Roversi background and recent work"

# Prepare questions
claude generate "interview questions based on guest background"

# Track tasks
backlog board

# Commit prep materials
git add interviews/guest-name/
git commit -m "Prep for Guest Name interview"

exit
```

---

### Use Case: AgentLens Development

```bash
# VM for AgentLens work
vmdev create agentlens-dev \
  --runtime python312,nodejs20 \
  --ai claude-sonnet \
  --skills ~/.vmdev/skills/agentlens

# Inside VM:
cd projects/agentlens

# Backend development
cd backend
python -m venv venv
source venv/bin/activate
pip install -r requirements.txt

# Frontend in parallel (bottom pane)
cd ../frontend
npm install
npm run dev

# Use Claude for feature development
claude code "implement the Context-Press scoring algorithm"

# Test
pytest tests/
npm test

# Commit
git add . && git commit -m "Implement Context-Press feature"
```

---

## 🚨 Troubleshooting Workflows

### Problem: VM Won't Start

```bash
# Check status
vmdev status my-project

# View logs
vmdev logs my-project

# Check system resources
vmdev doctor

# Try rebuilding
vmdev rebuild my-project

# If all else fails, delete and recreate
vmdev delete my-project
vmdev create my-project --runtime python311 --ai claude-sonnet
```

---

### Problem: Shared Folder Not Working

```bash
# Check VM info
vmdev info my-project

# Verify folder exists on host
ls -la ~/projects

# Check inside VM
vmdev ssh my-project
ls -la ~/projects
# Should see your files

# If empty, rebuild VM
exit
vmdev rebuild my-project
```

---

### Problem: Git Push Accidentally Works

```bash
# This should NEVER happen, but if it does:

# 1. Check Git config in VM
vmdev exec my-project git config --list

# 2. Verify pre-push hook
vmdev exec my-project cat ~/.git/hooks/pre-push

# 3. Rebuild VM (will fix config)
vmdev rebuild my-project

# 4. Report issue (this is a bug)
```

---

## 💡 Tips & Tricks

### Tip 1: Aliases for Speed

Add to your `~/.bashrc`:

```bash
alias vmc='vmdev create'
alias vms='vmdev start'
alias vml='vmdev list'
alias vmi='vmdev info'

# Quick create for common patterns
alias vmpy='vmdev create --runtime python311 --ai claude-sonnet'
alias vmjs='vmdev create --runtime nodejs20 --ai claude-sonnet'
alias vmfull='vmdev create --runtime python312,nodejs20,bun --ai claude-opus'
```

---

### Tip 2: Multiple Terminals

Work with multiple VMs simultaneously:

```bash
# Terminal 1
vmdev start project-a

# Terminal 2 (separate terminal window)
vmdev start project-b

# Terminal 3
vmdev list --running
# Shows both VMs running
```

---

### Tip 3: Pre-configured Templates

Create your own "meta-templates":

```bash
# ~/.bashrc
vmdev_web() {
    vmdev create "$1" \
      --runtime nodejs20,bun \
      --ai claude-sonnet \
      --memory 6144
}

vmdev_ml() {
    vmdev create "$1" \
      --runtime python312 \
      --ai claude-opus \
      --vcpu 8 \
      --memory 16384
}

# Usage
vmdev_web my-webapp
vmdev_ml ml-experiment
```

---

### Tip 4: Quick Info

```bash
# Quick status check
watch -n 2 'vmdev list'

# Monitor specific VM
watch -n 1 'vmdev status my-project'

# Tail logs in real-time
tail -f ~/.vmdev/vms/my-project/logs/vm.log
```

---

## 📊 Comparison: Before and After vmdev

### Before vmdev

```bash
# Install Python locally
pyenv install 3.11.0
pyenv global 3.11.0

# Create venv
python -m venv venv
source venv/bin/activate

# Install packages (pollutes local environment)
pip install ...

# Try different AI provider
# → Need to reconfigure Claude Code globally
# → Can't have multiple configs simultaneously

# Try different Python version
# → Need pyenv, potential conflicts
# → Virtual environments messy

# Clean up
# → Manually delete venvs, packages
# → Configuration scattered everywhere
```

### After vmdev

```bash
# Create isolated VM
vmdev create my-project --runtime python311 --ai claude-sonnet

# Everything isolated and clean
# → Own Python, packages, AI config
# → No conflicts with host
# → Easy cleanup: vmdev delete my-project

# Try different config
vmdev create my-project-opus --runtime python312 --ai claude-opus

# Two isolated environments, zero conflicts!
```

---

**Ready to start?** Pick a workflow that matches your needs and try it out! 🚀
