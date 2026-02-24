# Runtime Template: Node.js 20
# Provides Node.js 20 LTS with common package managers and dev tools
{ pkgs, ... }:

{
  environment.systemPackages = with pkgs; [
    # Node.js 20 LTS
    nodejs_20
    
    # Package managers
    nodePackages.npm
    nodePackages.yarn
    nodePackages.pnpm
    
    # Development tools
    nodePackages.typescript
    nodePackages.ts-node
    nodePackages.nodemon
    
    # Code quality
    nodePackages.eslint
    nodePackages.prettier
    
    # Build tools
    nodePackages.webpack
    nodePackages.vite
    
    # Testing
    nodePackages.jest
    nodePackages.mocha
  ];
  
  # Node.js environment variables
  environment.variables = {
    NODE_ENV = "development";
    NODE_VERSION = "20";
  };
  
  # Bash aliases for Node.js
  programs.bash.shellAliases = {
    node = "node";
    npm = "npm";
    npx = "npx";
    yarn = "yarn";
    pnpm = "pnpm";
    
    # Common npm commands
    ni = "npm install";
    nid = "npm install --save-dev";
    nr = "npm run";
    nt = "npm test";
    nstart = "npm start";
    nbuild = "npm run build";
    
    # Yarn shortcuts
    yi = "yarn install";
    ya = "yarn add";
    yad = "yarn add --dev";
    yr = "yarn run";
    
    # pnpm shortcuts
    pi = "pnpm install";
    pa = "pnpm add";
    pr = "pnpm run";
  };
  
  # npm configuration
  environment.etc."npmrc".text = ''
    # Increase timeout for slow connections
    fetch-timeout=60000
    
    # Use exact versions by default
    save-exact=true
    
    # Disable update notifier (annoying in VMs)
    update-notifier=false
  '';
  
  # Set npm config location
  environment.variables.NPM_CONFIG_USERCONFIG = "/etc/npmrc";
}
