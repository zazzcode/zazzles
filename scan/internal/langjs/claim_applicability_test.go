package langjs

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestStoredDocumentApplicability(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "server.ts", `
import express from 'express';
import * as MarsDB from 'marsdb';
const app = express(), cards = new MarsDB.Collection('cards');
app.post('/records', (req,res)=>cards.insert({label:req.body.label}));
app.get('/records', (req,res)=>cards.find({label:req.query.label}));
`)
	out, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	byStatus := map[bool]int{}
	for _, u := range out.Uses {
		if u.Kind == "nosql_query_candidate" {
			byStatus[analysis.StoredDocumentOnly(u)]++
		}
	}
	if byStatus[true] != 1 || byStatus[false] != 1 {
		t.Fatalf("expected only verified insert to be data only: %v", byStatus)
	}
}

func TestParticipantUpdateEvidence(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "server.ts", `
import express from 'express';
import * as MarsDB from 'marsdb';
import {expressjwt} from 'express-jwt';
const app = express(), cards = new MarsDB.Collection('cards');
app.post('/endorse',expressjwt({secret:'fixture'}),async (req,res)=>{
  const key=req.body.ref;
  const item=await cards.findOne({_id:key});
  if(!item) return res.sendStatus(404);
  const participants=item.contributors;
  if(participants.includes(req.auth.sub)) return res.sendStatus(409);
  await cards.update({_id:key},{$inc:{tally:1}});
  participants.push(req.auth.sub);
  await cards.update({_id:key},{$set:{contributors:participants}});
  res.sendStatus(200);
});
app.post('/change',expressjwt({secret:'fixture'}),async (req,res)=>{
  await cards.update({_id:req.body.ref},{$inc:{dailyQuota:1}});
  res.sendStatus(200);
});
`)
	out, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	byStatus := map[bool]int{}
	for _, u := range out.Uses {
		if u.Kind == analysis.AuthorizationKind {
			byStatus[analysis.ParticipationAuthorization(u)]++
		}
	}
	if byStatus[true] != 2 || byStatus[false] != 1 {
		t.Fatalf("expected paired updates, with no inference from the unrelated constant write: %v", byStatus)
	}
}
