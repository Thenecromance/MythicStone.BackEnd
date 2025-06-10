local queries = {
   }

 request = function()
     local random_query = queries[math.random(#queries)]
     local path = "/api" .. random_query

     return wrk.format("GET", path)
 end