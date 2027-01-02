package typechecker

import (
	"fmt"
	"strings"
)

const maxConstraintProofDepth = 128

type constraintProofStatus uint8

const (
	constraintProofActive constraintProofStatus = iota + 1
	constraintProofSucceeded
	constraintProofFailed
)

type constraintProof struct {
	status   constraintProofStatus
	anchored bool
	detail   string
	using    []callUsingProof
}

func (c *Checker) typeImplementsInterface(subject Type, iface InterfaceType, args []Type) (ok bool, detail string) {
	if c.appliedBoundProves(subject, iface, args) {
		return true, ""
	}
	label := canonicalConstraintProofKey(subject, iface, args)
	key := label
	if c.designations != nil {
		key += "|using:" + c.designations.cacheKey()
	}
	var usingMark int
	if c.callUsing != nil {
		key += ":" + string(c.callUsing.excluded)
		usingMark = len(c.callUsing.proofs)
	}
	if c.constraintProofs == nil {
		c.constraintProofs = make(map[string]*constraintProof)
	}
	if proof, exists := c.constraintProofs[key]; exists {
		switch proof.status {
		case constraintProofSucceeded:
			if c.callUsing != nil {
				c.callUsing.proofs = append(c.callUsing.proofs, proof.using...)
			}
			return true, ""
		case constraintProofFailed:
			return false, proof.detail
		case constraintProofActive:
			if proof.anchored {
				return true, ""
			}
			return false, fmt.Sprintf("recursive constraint proof for %s is not anchored", label)
		}
	}
	if len(c.constraintProofStack) >= maxConstraintProofDepth {
		return false, fmt.Sprintf(
			"recursive constraint proof exceeds %d distinct obligations and is not well-founded",
			maxConstraintProofDepth,
		)
	}

	proof := &constraintProof{status: constraintProofActive}
	c.constraintProofs[key] = proof
	c.constraintProofStack = append(c.constraintProofStack, key)
	defer func() {
		c.constraintProofStack = c.constraintProofStack[:len(c.constraintProofStack)-1]
		if ok {
			proof.status = constraintProofSucceeded
			proof.detail = ""
			if c.callUsing != nil {
				c.callUsing.proofs = append(c.callUsing.proofs, callUsingProof{subject: subject, iface: iface.InterfaceName, chosen: -1})
				proof.using = append([]callUsingProof(nil), c.callUsing.proofs[usingMark:]...)
			}
			return
		}
		if c.callUsing != nil {
			c.callUsing.proofs = c.callUsing.proofs[:usingMark]
		}
		proof.status = constraintProofFailed
		proof.detail = detail
	}()

	ok, detail = c.typeImplementsInterfaceUncached(subject, iface, args)
	if !ok && !isAmbiguousImplementationDetail(detail) {
		if hint := c.hiddenImplementationHint(subject, iface, args); hint != "" {
			detail = hint
		} else {
			note := c.otherUnionInterfaceNote(subject, iface.InterfaceName)
			if detail == "" {
				note = strings.TrimPrefix(note, "; ")
			}
			detail += note
		}
	}
	return ok, detail
}

func canonicalConstraintProofKey(subject Type, iface InterfaceType, args []Type) string {
	interfaceLabel := iface.InterfaceName
	if len(args) > 0 {
		interfaceLabel = formatInterfaceApplication(iface, args)
	}
	return fmt.Sprintf("%T:%s => %s", subject, formatType(subject), interfaceLabel)
}

func (c *Checker) anchorCurrentConstraintProof() {
	if len(c.constraintProofStack) == 0 || c.constraintProofs == nil {
		return
	}
	key := c.constraintProofStack[len(c.constraintProofStack)-1]
	if proof := c.constraintProofs[key]; proof != nil && proof.status == constraintProofActive {
		proof.anchored = true
	}
}
