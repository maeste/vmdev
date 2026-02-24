# Runtime Template: Python 3.11
# Provides Python 3.11 with common development tools and libraries
{ pkgs, ... }:

{
  environment.systemPackages = with pkgs; [
    # Python 3.11
    python311Full
    python311Packages.pip
    python311Packages.setuptools
    python311Packages.wheel
    
    # Virtual environment tools
    python311Packages.virtualenv
    python311Packages.poetry
    python311Packages.pipenv
    
    # Development tools
    python311Packages.ipython      # Enhanced REPL
    python311Packages.ipdb          # Debugger
    
    # Code quality tools
    python311Packages.black         # Formatter
    python311Packages.flake8        # Linter
    python311Packages.pylint        # Linter
    python311Packages.mypy          # Type checker
    
    # Testing tools
    python311Packages.pytest        # Testing framework
    python311Packages.pytest-cov    # Coverage
    python311Packages.pytest-xdist  # Parallel testing
    
    # Build tools
    python311Packages.build
    python311Packages.twine
  ];
  
  # Python-specific environment variables
  environment.variables = {
    PYTHONUNBUFFERED = "1";
    PIP_REQUIRE_VIRTUALENV = "true";
    PYTHON_VERSION = "3.11";
  };
  
  # Bash aliases for Python
  programs.bash.shellAliases = {
    py = "python3.11";
    python = "python3.11";
    pip = "python3.11 -m pip";
    venv = "python3.11 -m venv";
    
    # Quick venv activation
    activate = "source venv/bin/activate";
    
    # Poetry shortcuts
    pi = "poetry install";
    pr = "poetry run";
    ps = "poetry shell";
  };
  
  # Python startup file for enhanced REPL
  environment.etc."pythonrc".text = ''
    # Python REPL enhancements
    import sys
    import os
    
    # Enable tab completion
    try:
        import readline
        import rlcompleter
        readline.parse_and_bind("tab: complete")
    except ImportError:
        pass
    
    # Show Python version
    print(f"Python {sys.version}")
    print("Virtual environment:", os.environ.get('VIRTUAL_ENV', 'None'))
    print()
  '';
  
  environment.variables.PYTHONSTARTUP = "/etc/pythonrc";
}
