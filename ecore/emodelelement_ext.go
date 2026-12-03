// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
)

// EModelElementExt is the extension of the model object 'EFactory'
type EModelElementExt struct {
	EModelElementImpl
	// annotations is the list of annotations, in place of the field of EModelElementImpl: it is
	// created at the first access, and a metamodel is read by concurrent goroutines. Most elements
	// have no annotation: the list is not created with the element.
	annotations atomic.Pointer[EList]
}

func newEModelElementExt() *EModelElementExt {
	eElement := new(EModelElementExt)
	eElement.SetInterfaces(eElement)
	eElement.Initialize()
	return eElement
}

// GetEAnnotations returns the annotations, created at the first access: concurrent first
// readers all return the same list.
func (eModelElement *EModelElementExt) GetEAnnotations() EList {
	if annotations := eModelElement.annotations.Load(); annotations != nil {
		return *annotations
	}
	annotations := eModelElement.asInitializers().initEAnnotations()
	if !eModelElement.annotations.CompareAndSwap(nil, &annotations) {
		// created by another reader meanwhile
		return *eModelElement.annotations.Load()
	}
	return annotations
}

func (eModelElement *EModelElementExt) EIsSetFromID(featureID int) bool {
	if featureID == EMODEL_ELEMENT__EANNOTATIONS {
		annotations := eModelElement.annotations.Load()
		return annotations != nil && (*annotations).Size() != 0
	}
	return eModelElement.EModelElementImpl.EIsSetFromID(featureID)
}

func (eModelElement *EModelElementExt) EBasicInverseAdd(otherEnd EObject, featureID int, notifications ENotificationChain) ENotificationChain {
	if featureID == EMODEL_ELEMENT__EANNOTATIONS {
		return eModelElement.GetEAnnotations().(ENotifyingList).AddWithNotification(otherEnd, notifications)
	}
	return eModelElement.EModelElementImpl.EBasicInverseAdd(otherEnd, featureID, notifications)
}

func (eModelElement *EModelElementExt) EBasicInverseRemove(otherEnd EObject, featureID int, notifications ENotificationChain) ENotificationChain {
	if featureID == EMODEL_ELEMENT__EANNOTATIONS {
		return eModelElement.GetEAnnotations().(ENotifyingList).RemoveWithNotification(otherEnd, notifications)
	}
	return eModelElement.EModelElementImpl.EBasicInverseRemove(otherEnd, featureID, notifications)
}

func (eModelElement *EModelElementExt) GetEAnnotation(source string) EAnnotation {
	if annotations := eModelElement.annotations.Load(); annotations != nil {
		for itAnnotation := (*annotations).Iterator(); itAnnotation.HasNext(); {
			annotation := itAnnotation.Next().(EAnnotation)
			if annotation.GetSource() == source {
				return annotation
			}
		}
	}
	return nil
}

func (eModelElement *EModelElementExt) EObjectForFragmentSegment(uriFragmentSegment string) EObject {
	if len(uriFragmentSegment) > 0 {
		// Is the first character a special character, i.e., something other than '@'?
		firstCharacter := uriFragmentSegment[0]
		if firstCharacter != '@' {
			// Is it the start of a source URI of an annotation?
			if firstCharacter == '%' {
				// Find the closing '%' and make sure it's not just the opening '%'
				index := strings.LastIndex(uriFragmentSegment, "%")
				hasCount := false
				if index != 0 {
					// the closing '%' ends the segment, or is followed by a count
					hasCount = index+1 < len(uriFragmentSegment) && uriFragmentSegment[index+1] == '.'
					if index == len(uriFragmentSegment)-1 || hasCount {

						// DecodeResource all encoded characters.
						source := ""
						if encodedSource := uriFragmentSegment[1:index]; encodedSource != "%" {
							source, _ = url.PathUnescape(encodedSource)
						}

						// Check for a count, i.e., a '.' followed by a number.
						count := 0
						if hasCount {
							i, err := strconv.Atoi(uriFragmentSegment[index+2:])
							if err == nil {
								count = i
							}
						}

						// Look for the annotation with the matching source.
						for it := eModelElement.AsEObject().EContents().Iterator(); it.HasNext(); {
							eAnnotation, _ := it.Next().(EAnnotation)
							if eAnnotation != nil {
								otherSource := eAnnotation.GetSource()
								if source == otherSource {
									if count == 0 {
										return eAnnotation
									}
									count--
								}
							}
						}
						return nil
					}
				}
			}

			// Look for trailing count.
			index := strings.LastIndex(uriFragmentSegment, ".")
			name := uriFragmentSegment
			if index != -1 {
				name = uriFragmentSegment[:index]
			}
			count := 0
			if index != -1 {
				i, err := strconv.Atoi(uriFragmentSegment[index+1:])
				if err != nil {
					name = uriFragmentSegment
				} else {
					count = i
				}
			}

			if name == "%" {
				name = ""
			} else if unescaped, err := url.PathUnescape(name); err == nil {
				// EURIFragmentSegment escapes the name: the segment is unescaped to compare it
				name = unescaped
			}

			for it := eModelElement.AsEObject().EContents().Iterator(); it.HasNext(); {
				eNamedElement, _ := it.Next().(ENamedElement)
				if eNamedElement != nil {
					otherName := eNamedElement.GetName()
					if name == otherName {
						if count == 0 {
							return eNamedElement
						}
						count--
					}
				}
			}
			return nil
		}
	}
	return eModelElement.EModelElementImpl.EObjectForFragmentSegment(uriFragmentSegment)
}

func (eModelElement *EModelElementExt) EURIFragmentSegment(feature EStructuralFeature, object EObject) string {
	eNamedElement, _ := object.(ENamedElement)
	if eNamedElement != nil {
		name := eNamedElement.GetName()
		count := 0
		for it := eModelElement.EContents().(EObjectList).GetUnResolvedList().Iterator(); it.HasNext(); {
			otherEObject := it.Next().(EObject)
			if otherEObject == object {
				break
			}
			otherENamedElement, _ := otherEObject.(ENamedElement)
			if otherENamedElement != nil {
				otherName := otherENamedElement.GetName()
				if name == otherName {
					count++
				}
			}
		}
		if len(name) == 0 {
			name = "%"
		} else {
			name = url.PathEscape(name)
		}
		if count > 0 {
			return name + "." + fmt.Sprintf("%d", count)
		}
		return name

	}
	eAnnotation, _ := object.(EAnnotation)
	if eAnnotation != nil {
		source := eAnnotation.GetSource()
		count := 0
		for it := eModelElement.EContents().Iterator(); it.HasNext(); {
			otherEObject := it.Next().(EObject)
			if otherEObject == object {
				break
			}
			otherEAnnotation, _ := otherEObject.(EAnnotation)
			if otherEAnnotation != nil {
				otherSource := otherEAnnotation.GetSource()
				if source == otherSource {
					count++
				}
			}
		}

		result := "%"
		if len(source) == 0 {
			result += "%"
		} else {
			result += url.PathEscape(source)
		}
		result += "%"
		if count > 0 {
			result += "." + fmt.Sprintf("%d", count)
		}
		return result
	}
	return eModelElement.EModelElementImpl.EURIFragmentSegment(feature, object)
}
