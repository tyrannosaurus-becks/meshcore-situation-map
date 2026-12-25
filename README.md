# MeshCore Situation Map

The main reason many people have MeshCore is to understand what's going on around them after a major emergency like an earthquake, where communication is down. Some questions they might have are:

- Where can I get resources like shelter, food, and water?
- Where are the roads passable? Where are they out?
- Does anywhere nearby need volunteers to help?
- What DM's did I miss?
- What messages in this channel did I miss?

If we were Tony Stark, we would ask Jarvis. Jarvis might show us a cool 3D projected map of the current situation with little pins everywhere and Tony might exclaim, aha, the team should take X route! Or Tony might ask Jarvis how to get to Timbuktu, who would then simply recommend a route. 

This repo is an exploration of iteratively moving towards those use cases. We need to:
- Have the bot respond to a liveliness check (ex. /ping)
- Replay DM's (ex. /replay 10)
- Replay channel messages (ex. /replay 32)
- Read messages from a channel where people are encouraged to post, "X bridge is out", "Y hospital needs volunteers", "X building has a warming shelter", and "X city has its power up and functioning gas stations", all in natural language
- Use locally-hosted AI to interpret them
- Add pins to a locally hosted map stored locally describing the currently known information, including its recency/staleness
- Make the map directly visible via a local html page for owners of the computer running the application
- Make AI able to answer questions in a channel for those who can't directly see the map, in a way that can be succinctly posted to a channel (ex. /map Where's the nearest open hospital?)

# Architectural Guidelines

- Absolutely ZERO code in this repo can assume the server's internet is up - it can ONLY talk to MeshCore
- Therefore, all data and AI models must run locally and must be pre-cached at application start time
- This model must be as conservative as possible in using MeshCore "bandwidth" - for example, if asked "Where bridges are out," instead of responding with a list, the bot must ask the user to clarify where they want to go and give a succinct answer - it doesn't send all the data, only the result of its computations
