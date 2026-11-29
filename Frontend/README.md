# TrackWeb

## Contents
```
 TrackWeb/
   ├── public/
   ├── src/
   │   ├── api/               
   │   ├── assets/            
   │   ├── components/        
   │   ├── router/            
   │   ├── views/             
   │   ├── App.vue            
   │   └── main.js            
   ├── index.html             
   ├── package.json           
   ├── vue.config.js          
   └── README.md              
```

## Requirements

- Node.js >= 14.0.0
- npm >= 6.0.0

This system was developed by using Vue 3 with Node.js language.

## User guide

The system provides the following functions:

- **Dashboard**: Display blockchain information and system overview
- **User Management**: Create, update, and manage user accounts
- **Token Management**: Initialize and manage tokens, query token information
- **Liquidity Pool**: Manage liquidity pools, stake and unstake operations
- **Trading**: Buy and sell tokens (BTC and ETH)
- **Transactions**: Query transaction records and history
- **System**: View system information and node status
- **User Search**: Search for specific user information

To run our system, you need to start the Fabric network and backend API service first. Then run:

```
# Change to the specified directory
cd ./TrackWeb

# Install dependencies (first time only)
npm install

# Run the development server
npm run serve
```

To build for production:

```
npm run build
```

If your backend API is not running on `localhost:8080`, you may need to modify the **`src/api/fabric.js`** file to update the `baseURL` configuration.

